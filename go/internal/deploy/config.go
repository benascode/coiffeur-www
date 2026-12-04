// Package deploy publishes the website to the Hostpoint webspace: it writes
// the contact form configuration outside the web root and syncs the site
// files with rsync. All settings come from environment variables so the
// same binary works in GitHub Actions and GitLab CI.
package deploy

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
)

// Defaults for optional settings.
const (
	DefaultSMTPHost  = "asmtp.mail.hostpoint.ch"
	DefaultSMTPPort  = 465
	DefaultRateLimit = 5
)

// targetPattern accepts exactly one web root below www/, e.g. www/example.ch/.
// rsync --delete into anything else could wipe other sites or the home folder.
var targetPattern = regexp.MustCompile(`^www/[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+/$`)

// hostPattern is a plain DNS host name (no user, port or options).
var hostPattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*$`)

// userPattern is a plain SSH user name.
var userPattern = regexp.MustCompile(`^[a-z_][a-z0-9_.-]*$`)

// Target is where the site goes.
type Target struct {
	Host string // SSH_HOST
	User string // SSH_USER
	Dir  string // REMOTE_TARGET, relative to the home folder, e.g. www/example.ch/
}

// Contact is the configuration read by contact.php (JSON keys must match).
type Contact struct {
	SMTPHost  string `json:"smtp_host"`
	SMTPPort  int    `json:"smtp_port"`
	SMTPUser  string `json:"smtp_user"`
	SMTPPass  string `json:"smtp_pass"`
	From      string `json:"from"`
	To        string `json:"to"`
	RateLimit int    `json:"rate_limit_per_hour"`
}

// Config is everything a deploy needs.
type Config struct {
	Target  Target
	Contact Contact
}

// TargetFromEnv reads and validates SSH_HOST, SSH_USER and REMOTE_TARGET.
func TargetFromEnv(getenv func(string) string) (Target, error) {
	t := Target{
		Host: strings.TrimSpace(getenv("SSH_HOST")),
		User: strings.TrimSpace(getenv("SSH_USER")),
		Dir:  strings.TrimSpace(getenv("REMOTE_TARGET")),
	}
	var errs []error
	if !hostPattern.MatchString(t.Host) {
		errs = append(errs, errors.New("SSH_HOST must be a host name"))
	}
	if !userPattern.MatchString(t.User) {
		errs = append(errs, errors.New("SSH_USER must be a plain user name"))
	}
	if !targetPattern.MatchString(t.Dir) {
		errs = append(errs, errors.New("REMOTE_TARGET must look like www/<domain>/ (e.g. www/example.ch/)"))
	}
	return t, errors.Join(errs...)
}

// FromEnv reads and validates the complete deploy configuration.
func FromEnv(getenv func(string) string) (Config, error) {
	t, err := TargetFromEnv(getenv)
	errs := []error{err}

	c := Contact{
		SMTPHost: strings.TrimSpace(getenv("SMTP_HOST")),
		SMTPUser: strings.TrimSpace(getenv("SMTP_USER")),
		SMTPPass: getenv("SMTP_PASSWORD"),
		From:     strings.TrimSpace(getenv("CONTACT_FROM")),
		To:       strings.TrimSpace(getenv("CONTACT_TO")),
	}
	if c.SMTPHost == "" {
		c.SMTPHost = DefaultSMTPHost
	} else if !hostPattern.MatchString(c.SMTPHost) {
		errs = append(errs, errors.New("SMTP_HOST must be a host name"))
	}
	port, err := positiveInt(getenv("SMTP_PORT"), DefaultSMTPPort, "SMTP_PORT")
	c.SMTPPort = port
	errs = append(errs, err)
	if err == nil && port > 65535 {
		errs = append(errs, errors.New("SMTP_PORT must be at most 65535"))
	}
	c.RateLimit, err = positiveInt(getenv("CONTACT_RATE_LIMIT"), DefaultRateLimit, "CONTACT_RATE_LIMIT")
	errs = append(errs, err)

	if c.SMTPUser == "" {
		errs = append(errs, errors.New("SMTP_USER must be set"))
	}
	if c.SMTPPass == "" {
		errs = append(errs, errors.New("SMTP_PASSWORD must be set"))
	}
	errs = append(errs, checkAddress("CONTACT_FROM", c.From), checkAddress("CONTACT_TO", c.To))

	return Config{Target: t, Contact: c}, errors.Join(errs...)
}

func positiveInt(raw string, def int, name string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a positive number", name)
	}
	return n, nil
}

// checkAddress accepts a bare e-mail address only: no display name, no line
// breaks (the value ends up in mail headers).
func checkAddress(name, value string) error {
	if value == "" {
		return fmt.Errorf("%s must be set", name)
	}
	a, err := mail.ParseAddress(value)
	if err != nil || a.Name != "" || a.Address != value {
		return fmt.Errorf("%s must be a plain e-mail address", name)
	}
	// contact.php checks the address with FILTER_VALIDATE_EMAIL, which wants
	// an ASCII address with a dotted domain; accept the same here.
	at := strings.LastIndexByte(value, '@')
	domain := value[at+1:]
	if !strings.Contains(domain, ".") || !hostPattern.MatchString(domain) || !isASCII(value) {
		return fmt.Errorf("%s must be an e-mail address with a full domain (e.g. info@example.ch)", name)
	}
	return nil
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

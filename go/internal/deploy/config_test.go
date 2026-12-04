package deploy

import (
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		"SSH_HOST":      "sl0000.web.example.ch",
		"SSH_USER":      "webuser",
		"REMOTE_TARGET": "www/example.ch/",
		"SMTP_USER":     "noreply@example.ch",
		"SMTP_PASSWORD": `p"a$s\word`,
		"CONTACT_FROM":  "noreply@example.ch",
		"CONTACT_TO":    "info@example.ch",
	}
}

func TestTargetPattern(t *testing.T) {
	tests := []struct {
		dir string
		ok  bool
	}{
		{"www/example.ch/", true},
		{"www/sub.example.ch/", true},
		{"www/my-site.example.co.uk/", true},
		{"", false},
		{"www/", false},
		{"www/../", false},
		{"www/./", false},
		{"www/example.ch", false},
		{"www/example.ch/sub/", false},
		{"www/example/", false},
		{"/www/example.ch/", false},
		{"www/Example.ch/", false},
		{"www/-example.ch/", false},
		{"other/example.ch/", false},
	}
	for _, tt := range tests {
		if got := targetPattern.MatchString(tt.dir); got != tt.ok {
			t.Errorf("targetPattern(%q) = %v, want %v", tt.dir, got, tt.ok)
		}
	}
}

func TestFromEnvValid(t *testing.T) {
	cfg, err := FromEnv(env(validEnv()))
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	c := cfg.Contact
	if c.SMTPHost != DefaultSMTPHost || c.SMTPPort != DefaultSMTPPort || c.RateLimit != DefaultRateLimit {
		t.Errorf("defaults not applied: %+v", c)
	}
	if c.SMTPPass != `p"a$s\word` {
		t.Errorf("password changed: %q", c.SMTPPass)
	}
	if cfg.Target.Dir != "www/example.ch/" {
		t.Errorf("target = %q", cfg.Target.Dir)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	e := validEnv()
	e["SMTP_HOST"] = "smtp.example.ch"
	e["SMTP_PORT"] = "587"
	e["CONTACT_RATE_LIMIT"] = "10"
	cfg, err := FromEnv(env(e))
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	if cfg.Contact.SMTPHost != "smtp.example.ch" || cfg.Contact.SMTPPort != 587 || cfg.Contact.RateLimit != 10 {
		t.Errorf("overrides not applied: %+v", cfg.Contact)
	}
}

func TestFromEnvErrors(t *testing.T) {
	tests := []struct {
		name, key, value, want string
	}{
		{"missing password", "SMTP_PASSWORD", "", "SMTP_PASSWORD must be set"},
		{"missing user", "SMTP_USER", "", "SMTP_USER must be set"},
		{"bad port", "SMTP_PORT", "abc", "SMTP_PORT must be a positive number"},
		{"zero port", "SMTP_PORT", "0", "SMTP_PORT must be a positive number"},
		{"huge port", "SMTP_PORT", "70000", "at most 65535"},
		{"bad rate", "CONTACT_RATE_LIMIT", "-1", "CONTACT_RATE_LIMIT must be a positive number"},
		{"bad smtp host", "SMTP_HOST", "smtp.example.ch:25", "SMTP_HOST must be a host name"},
		{"from with name", "CONTACT_FROM", "Web <noreply@example.ch>", "CONTACT_FROM must be a plain e-mail address"},
		{"to with newline", "CONTACT_TO", "info@example.ch\nBcc: x@example.org", "CONTACT_TO must be a plain e-mail address"},
		{"missing to", "CONTACT_TO", "", "CONTACT_TO must be set"},
		{"single-label domain", "CONTACT_TO", "info@example", "full domain"},
		{"non-ascii", "CONTACT_TO", "info@exämple.ch", "full domain"},
		{"bad target", "REMOTE_TARGET", "www/../", "REMOTE_TARGET must look like"},
		{"host with user", "SSH_HOST", "root@example.ch", "SSH_HOST must be a host name"},
		{"host as option", "SSH_HOST", "-oProxyCommand=x", "SSH_HOST must be a host name"},
		{"user with space", "SSH_USER", "a b", "SSH_USER must be a plain user name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := validEnv()
			e[tt.key] = tt.value
			_, err := FromEnv(env(e))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestFromEnvReportsAllErrors(t *testing.T) {
	_, err := FromEnv(env(map[string]string{}))
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"SSH_HOST", "SSH_USER", "REMOTE_TARGET", "SMTP_USER", "SMTP_PASSWORD", "CONTACT_FROM", "CONTACT_TO"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

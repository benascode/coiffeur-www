package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ContactConfigFile is the name of the contact form configuration. It is
// specific to this site, so several sites can share one webspace.
const ContactConfigFile = "coiffeur-contact.json"

// ContactConfigPath is where contact.php looks for its configuration:
// two levels above the web root, i.e. ~/private/ for www/<domain>/.
const ContactConfigPath = "private/" + ContactConfigFile

// remoteWriteConfig stores stdin as the contact configuration (mode 0600).
// It writes to a unique temporary file first and only replaces the real
// file when exactly the expected number of bytes (%d) arrived.
const remoteWriteConfig = `umask 077 && mkdir -p private && ` +
	`t=$(mktemp private/.contact.XXXXXX) && cat > "$t" && test "$(( $(wc -c < "$t") ))" -eq %d && ` +
	`mv "$t" ` + ContactConfigPath + ` || { rm -f "$t"; exit 1; }`

// requiredFiles and requiredDirs must exist in the site directory; rsync
// --delete would otherwise remove them (and the security headers) live.
var (
	requiredFiles = []string{"index.html", "contact.php", ".htaccess"}
	requiredDirs  = []string{"assets", "pages"}
)

// forbidden must never be published: the contact configuration holds the
// SMTP password and belongs outside the web root.
var forbidden = []string{"private", ContactConfigFile}

// rsyncExcludes keep local clutter and secrets out of the web root.
var rsyncExcludes = []string{".DS_Store", ".git*", "/private/", "/" + ContactConfigFile}

// RemoteRsync is the rsync binary on the Hostpoint servers (FreeBSD).
const RemoteRsync = "/usr/local/bin/rsync"

// Runner runs an external command. Tests replace it.
type Runner func(ctx context.Context, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error

// Deployer publishes a site directory.
type Deployer struct {
	Config  Config
	Site    string // local site directory, e.g. apps
	KeyFile string // SSH private key
	DryRun  bool   // rsync --dry-run, no configuration upload
	Run     Runner
	Out     io.Writer
	Err     io.Writer
}

// sshOptions are shared by ssh and rsync. The host key must already be in
// ~/.ssh/known_hosts (pinned by the pipeline); unknown keys are refused.
func (d *Deployer) sshOptions() []string {
	return []string{
		"-i", d.KeyFile,
		"-o", "IdentitiesOnly=yes",
		"-o", "StrictHostKeyChecking=yes",
		"-o", "BatchMode=yes",
	}
}

// Deploy writes the contact configuration and then syncs the site.
func (d *Deployer) Deploy(ctx context.Context) error {
	if err := d.checkSite(); err != nil {
		return err
	}
	if d.DryRun {
		fmt.Fprintln(d.Out, "Dry run: contact configuration not uploaded.")
	} else {
		if err := d.WriteContactConfig(ctx); err != nil {
			return err
		}
		fmt.Fprintln(d.Out, "Contact form configuration written.")
	}
	return d.Sync(ctx)
}

// checkSite resolves the site directory once (the same path is used for
// rsync) and makes sure it is a complete website without secrets.
func (d *Deployer) checkSite() error {
	if strings.TrimSpace(d.Site) == "" {
		return errors.New("site directory must not be empty")
	}
	abs, err := filepath.Abs(d.Site)
	if err != nil {
		return fmt.Errorf("site directory: %w", err)
	}
	if abs == filepath.Dir(abs) {
		return errors.New("site directory must not be the filesystem root")
	}
	d.Site = abs
	for _, f := range requiredFiles {
		fi, err := os.Stat(filepath.Join(abs, f))
		if err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("site directory %s: %s missing or not a file", abs, f)
		}
	}
	for _, dir := range requiredDirs {
		fi, err := os.Stat(filepath.Join(abs, dir))
		if err != nil || !fi.IsDir() {
			return fmt.Errorf("site directory %s: %s/ missing", abs, dir)
		}
	}
	for _, f := range forbidden {
		if _, err := os.Lstat(filepath.Join(abs, f)); err == nil {
			return fmt.Errorf("site directory %s contains %s, which must never be published", abs, f)
		}
	}
	return nil
}

func (d *Deployer) remote() string {
	return d.Config.Target.User + "@" + d.Config.Target.Host
}

// WriteContactConfig uploads the JSON configuration through stdin, so the
// password never appears on a command line.
func (d *Deployer) WriteContactConfig(ctx context.Context) error {
	body, err := json.Marshal(d.Config.Contact)
	if err != nil {
		return fmt.Errorf("encode contact configuration: %w", err)
	}
	args := append(d.sshOptions(), d.remote(), fmt.Sprintf(remoteWriteConfig, len(body)))
	if err := d.Run(ctx, "ssh", args, bytes.NewReader(body), d.Out, d.Err); err != nil {
		return fmt.Errorf("write contact configuration: %w", err)
	}
	return nil
}

// Sync mirrors the site directory to the web root. Unchanged files keep
// their timestamps on the server (--checksum, no -t).
func (d *Deployer) Sync(ctx context.Context) error {
	args := []string{"-rlpvz", "--checksum", "--delete"}
	for _, e := range rsyncExcludes {
		args = append(args, "--exclude", e)
	}
	args = append(args,
		"-e", "ssh "+strings.Join(d.sshOptions(), " "),
		"--rsync-path="+RemoteRsync,
		"--chmod=Du=rwx,Dg=rx,Do=rx,Fu=rw,Fg=r,Fo=r",
	)
	if d.DryRun {
		args = append(args, "--dry-run")
	}
	args = append(args, strings.TrimSuffix(d.Site, "/")+"/", d.remote()+":"+d.Config.Target.Dir)
	if err := d.Run(ctx, "rsync", args, nil, d.Out, d.Err); err != nil {
		return fmt.Errorf("rsync: %w", err)
	}
	return nil
}

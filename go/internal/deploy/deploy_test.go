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
	"slices"
	"strings"
	"testing"
)

type call struct {
	name  string
	args  []string
	stdin string
}

type fakeRunner struct {
	calls []call
	fail  string // command name that fails
}

func (f *fakeRunner) run(_ context.Context, name string, args []string, stdin io.Reader, _, _ io.Writer) error {
	c := call{name: name, args: args}
	if stdin != nil {
		b, _ := io.ReadAll(stdin)
		c.stdin = string(b)
	}
	f.calls = append(f.calls, c)
	if name == f.fail {
		return errors.New("exit status 1")
	}
	return nil
}

// newSite creates a minimal complete website directory.
func newSite(t *testing.T) string {
	t.Helper()
	site := t.TempDir()
	for _, f := range requiredFiles {
		if err := os.WriteFile(filepath.Join(site, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range requiredDirs {
		if err := os.Mkdir(filepath.Join(site, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return site
}

func newDeployer(t *testing.T, f *fakeRunner) *Deployer {
	t.Helper()
	site := newSite(t)
	cfg, err := FromEnv(env(validEnv()))
	if err != nil {
		t.Fatal(err)
	}
	return &Deployer{
		Config:  cfg,
		Site:    site,
		KeyFile: "/home/runner/.ssh/deploy_key",
		Run:     f.run,
		Out:     &bytes.Buffer{},
		Err:     &bytes.Buffer{},
	}
}

func TestDeployOrderAndArguments(t *testing.T) {
	f := &fakeRunner{}
	d := newDeployer(t, f)
	if err := d.Deploy(context.Background()); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if len(f.calls) != 3 || f.calls[0].name != "ssh" || f.calls[1].name != "rsync" || f.calls[2].name != "rsync" {
		t.Fatalf("calls = %+v, want ssh, then rsync twice", f.calls)
	}

	ssh := f.calls[0]
	for _, want := range []string{"StrictHostKeyChecking=yes", "IdentitiesOnly=yes", "BatchMode=yes", "webuser@sl0000.web.example.ch"} {
		if !slices.Contains(ssh.args, want) {
			t.Errorf("ssh args %v miss %q", ssh.args, want)
		}
	}
	// The password must travel through stdin only.
	for _, a := range slices.Concat(ssh.args, f.calls[1].args, f.calls[2].args) {
		if strings.Contains(a, `p"a$s\word`) {
			t.Fatalf("password on the command line: %q", a)
		}
	}
	var got Contact
	if err := json.Unmarshal([]byte(ssh.stdin), &got); err != nil {
		t.Fatalf("stdin is not JSON: %v", err)
	}
	if got != d.Config.Contact {
		t.Errorf("uploaded %+v, want %+v", got, d.Config.Contact)
	}
	for _, key := range []string{`"smtp_host"`, `"smtp_port"`, `"smtp_user"`, `"smtp_pass"`, `"from"`, `"to"`, `"rate_limit_per_hour"`} {
		if !strings.Contains(ssh.stdin, key) {
			t.Errorf("JSON misses key %s (contact.php reads it)", key)
		}
	}
	remote := ssh.args[len(ssh.args)-1]
	if !strings.Contains(remote, "mv \"$t\" private/coiffeur-contact.json") {
		t.Errorf("remote command = %q", remote)
	}
	if want := fmt.Sprintf("-eq %d &&", len(ssh.stdin)); !strings.Contains(remote, want) {
		t.Errorf("remote command does not check the size (%s): %q", want, remote)
	}

	// First pass: everything but the pages, nothing deleted.
	assets := f.calls[1].args
	if slices.Contains(assets, "--delete-delay") || !slices.Contains(assets, "*.html") {
		t.Errorf("first rsync pass must exclude *.html and not delete: %v", assets)
	}
	rsync := f.calls[2].args
	if slices.Contains(rsync, "*.html") {
		t.Errorf("second rsync pass must include the pages: %v", rsync)
	}
	n := len(rsync)
	if rsync[n-2] != d.Site+"/" || rsync[n-1] != "webuser@sl0000.web.example.ch:www/example.ch/" {
		t.Errorf("rsync source/destination = %v", rsync[n-2:])
	}
	for _, want := range []string{"--delete-delay", "--checksum", "--rsync-path=" + RemoteRsync, "H private/", "H *-contact.json"} {
		if !slices.Contains(rsync, want) {
			t.Errorf("rsync args %v miss %q", rsync, want)
		}
	}
	if slices.Contains(rsync, "--exclude") {
		t.Error("--exclude also protects server files from --delete; use sender-side filters")
	}
	if slices.Contains(rsync, "--dry-run") {
		t.Error("unexpected --dry-run")
	}
}

func TestDeployStopsWhenConfigUploadFails(t *testing.T) {
	f := &fakeRunner{fail: "ssh"}
	d := newDeployer(t, f)
	err := d.Deploy(context.Background())
	if err == nil || !strings.Contains(err.Error(), "write contact configuration") {
		t.Fatalf("error = %v", err)
	}
	if len(f.calls) != 1 {
		t.Fatalf("rsync ran after failed upload: %+v", f.calls)
	}
}

func TestDeployDryRun(t *testing.T) {
	f := &fakeRunner{}
	d := newDeployer(t, f)
	d.DryRun = true
	if err := d.Deploy(context.Background()); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if len(f.calls) != 1 || f.calls[0].name != "rsync" || !slices.Contains(f.calls[0].args, "--dry-run") {
		t.Fatalf("calls = %+v, want only rsync --dry-run", f.calls)
	}
}

func TestDeployRefusesBadSites(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T) string
		want  string
	}{
		{"empty path", func(*testing.T) string { return "" }, "must not be empty"},
		{"root", func(*testing.T) string { return "/" }, "filesystem root"},
		{"empty dir", func(t *testing.T) string { return t.TempDir() }, "index.html missing"},
		{"no htaccess", func(t *testing.T) string {
			s := newSite(t)
			_ = os.Remove(filepath.Join(s, ".htaccess"))
			return s
		}, ".htaccess missing"},
		{"index is a dir", func(t *testing.T) string {
			s := newSite(t)
			_ = os.Remove(filepath.Join(s, "index.html"))
			_ = os.Mkdir(filepath.Join(s, "index.html"), 0o700)
			return s
		}, "index.html missing or not a file"},
		{"no pages", func(t *testing.T) string {
			s := newSite(t)
			_ = os.Remove(filepath.Join(s, "pages"))
			return s
		}, "pages/ missing"},
		{"contains config", func(t *testing.T) string {
			s := newSite(t)
			_ = os.WriteFile(filepath.Join(s, "coiffeur-contact.json"), []byte("{}"), 0o600)
			return s
		}, "must never be published"},
		{"contains private", func(t *testing.T) string {
			s := newSite(t)
			_ = os.Mkdir(filepath.Join(s, "private"), 0o700)
			return s
		}, "must never be published"},
		{"config in a subdirectory", func(t *testing.T) string {
			s := newSite(t)
			_ = os.WriteFile(filepath.Join(s, "assets", "coiffeur-contact.json"), []byte("{}"), 0o600)
			return s
		}, "must never be published"},
		{"unbuilt source", func(t *testing.T) string {
			s := newSite(t)
			_ = os.WriteFile(filepath.Join(s, "site.json"), []byte("{}"), 0o600)
			return s
		}, "must never be published"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRunner{}
			d := newDeployer(t, f)
			d.Site = tt.setup(t)
			err := d.Deploy(context.Background())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if len(f.calls) != 0 {
				t.Fatalf("commands ran: %+v", f.calls)
			}
		})
	}
}

package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testEnv(home string) func(string) string {
	m := map[string]string{
		"HOME":          home,
		"SSH_HOST":      "sl0000.web.example.ch",
		"SSH_USER":      "webuser",
		"REMOTE_TARGET": "www/example.ch/",
		"SMTP_USER":     "noreply@example.ch",
		"SMTP_PASSWORD": "secret",
		"CONTACT_FROM":  "noreply@example.ch",
		"CONTACT_TO":    "info@example.ch",
	}
	return func(k string) string { return m[k] }
}

func noRun(context.Context, string, []string, io.Reader, io.Writer, io.Writer) error {
	return nil
}

func TestRunCommands(t *testing.T) {
	tests := []struct {
		args    []string
		wantErr string
		wantOut string
	}{
		{nil, "missing command", ""},
		{[]string{"nope"}, `unknown command "nope"`, ""},
		{[]string{"version"}, "", "dev"},
		{[]string{"help"}, "", "Commands:"},
		{[]string{"check"}, "", "Settings OK. Target: www/example.ch/"},
		{[]string{"check", "x"}, "takes no arguments", ""},
	}
	for _, tt := range tests {
		var out, errOut bytes.Buffer
		err := run(context.Background(), tt.args, testEnv(t.TempDir()), &out, &errOut, noRun)
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("%v: error = %v, want %q", tt.args, err, tt.wantErr)
			}
			continue
		}
		if err != nil || !strings.Contains(out.String(), tt.wantOut) {
			t.Errorf("%v: err=%v out=%q, want %q", tt.args, err, out.String(), tt.wantOut)
		}
	}
}

func TestDeployUsesDefaultKeyAndSite(t *testing.T) {
	home := t.TempDir()
	key := filepath.Join(home, ".ssh", "deploy_key")
	if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	site := t.TempDir()
	for _, f := range []string{"index.html", "contact.php", ".htaccess"} {
		if err := os.WriteFile(filepath.Join(site, f), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{"assets", "pages"} {
		if err := os.Mkdir(filepath.Join(site, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	var names []string
	runner := func(_ context.Context, name string, args []string, _ io.Reader, _, _ io.Writer) error {
		names = append(names, name)
		if !strings.Contains(strings.Join(args, " "), key) {
			t.Errorf("%s does not use key %s: %v", name, key, args)
		}
		return nil
	}
	var out bytes.Buffer
	if err := run(context.Background(), []string{"deploy", "--site", site}, testEnv(home), &out, io.Discard, runner); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if strings.Join(names, ",") != "ssh,rsync,rsync" {
		t.Errorf("commands = %v", names)
	}
}

func TestDeployRejectsBadKeyPath(t *testing.T) {
	for _, key := range []string{"", "/tmp/my key", "/nonexistent/key"} {
		err := run(context.Background(), []string{"deploy", "--key", key}, testEnv(t.TempDir()), io.Discard, io.Discard, noRun)
		if err == nil {
			t.Errorf("key %q accepted", key)
		}
	}
}

func TestDeployRejectsExtraArgs(t *testing.T) {
	err := run(context.Background(), []string{"deploy", "extra"}, testEnv(t.TempDir()), io.Discard, io.Discard, noRun)
	if err == nil || !strings.Contains(err.Error(), "unexpected arguments") {
		t.Fatalf("error = %v", err)
	}
}

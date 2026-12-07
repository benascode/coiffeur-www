// Command sitectl deploys the coiffeur website to Hostpoint.
//
//	sitectl build [flags]         build the published site (dist/) from the source (apps/)
//	sitectl check                 validate the deploy settings (no network)
//	sitectl deploy [flags]        write the contact form configuration, then rsync the site
//	sitectl version
//
// Settings come from environment variables, see README.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/benascode/coiffeur-www/go/internal/build"
	"github.com/benascode/coiffeur-www/go/internal/deploy"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `Usage: sitectl <command> [flags]

Commands:
  build     build the published site from the source (--site apps --out dist)
  check     validate the deploy settings from the environment (no network)
  deploy    write the contact form configuration and sync the site
  version   print the version

Environment:
  SSH_HOST, SSH_USER, REMOTE_TARGET (www/<domain>/)
  SMTP_USER, SMTP_PASSWORD, CONTACT_FROM, CONTACT_TO
  optional: SMTP_HOST, SMTP_PORT, CONTACT_RATE_LIMIT
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr, execRunner)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitectl:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer, runner deploy.Runner) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return errors.New("missing command")
	}
	switch args[0] {
	case "version", "--version":
		fmt.Fprintln(stdout, version)
		return nil
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return nil
	case "check":
		if len(args) > 1 {
			return fmt.Errorf("check takes no arguments")
		}
		cfg, err := deploy.FromEnv(getenv)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Settings OK. Target: %s\n", cfg.Target.Dir)
		return nil
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "deploy":
		return runDeploy(ctx, args[1:], getenv, stdout, stderr, runner)
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runDeploy(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer, runner deploy.Runner) error {
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	fs.SetOutput(stderr)
	site := fs.String("site", "dist", "built site directory (sitectl build)")
	key := fs.String("key", defaultKey(getenv), "SSH private key")
	dryRun := fs.Bool("dry-run", false, "show what rsync would change; do not upload the contact configuration")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	// The key path is passed to rsync inside the -e command string.
	if *key == "" || strings.ContainsAny(*key, " \t\n'\"") {
		return errors.New("--key must be a path without spaces or quotes")
	}
	if _, err := os.Stat(*key); err != nil {
		return fmt.Errorf("SSH key: %w", err)
	}

	var cfg deploy.Config
	var err error
	if *dryRun {
		cfg.Target, err = deploy.TargetFromEnv(getenv)
	} else {
		cfg, err = deploy.FromEnv(getenv)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Deploy target: %s\n", cfg.Target.Dir)

	d := &deploy.Deployer{
		Config:  cfg,
		Site:    *site,
		KeyFile: *key,
		DryRun:  *dryRun,
		Run:     runner,
		Out:     stdout,
		Err:     stderr,
	}
	return d.Deploy(ctx)
}

func runBuild(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	site := fs.String("site", "apps", "source site directory")
	out := fs.String("out", "dist", "output directory (replaced)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if err := build.Build(*site, *out); err != nil {
		return fmt.Errorf("build: %w", err)
	}
	fmt.Fprintf(stdout, "Built %s from %s.\n", *out, *site)
	return nil
}

func defaultKey(getenv func(string) string) string {
	home := getenv("HOME")
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".ssh", "deploy_key")
}

func execRunner(ctx context.Context, name string, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

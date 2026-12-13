package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/kinabcd/sshole/internal/config"
	"github.com/kinabcd/sshole/internal/keys"
	"github.com/kinabcd/sshole/internal/server"
	"github.com/kinabcd/sshole/internal/svc"
	"golang.org/x/term"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

const (
	serviceName        = "sshole"
	serviceDisplayName = "sshole"
	serviceDescription = "sshole SSH Server"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("TRIGGER: panic in main — process is exiting", "panic", r)
		}
	}()

	fs := flag.NewFlagSet("sshole", flag.ContinueOnError)
	fs.Usage = usage
	dirOverride := fs.String("dir", "", "config directory (overrides SSHOLE_CONFIG_DIR; default: current directory)")
	listenOverride := fs.String("listen", "", "override the configured listen address (e.g. :22007)")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println("sshole", version)
		return
	}
	args := fs.Args()

	if len(args) > 0 {
		var err error
		switch args[0] {
		case "svc":
			if len(args) != 2 {
				usage()
				os.Exit(2)
			}
			err = runSvcCommand(args[1], *dirOverride, *listenOverride)
		case "password":
			if len(args) > 2 {
				usage()
				os.Exit(2)
			}
			switch {
			case len(args) == 2 && args[1] == "-d":
				err = runClearPasswordCommand(*dirOverride)
			case len(args) == 2:
				err = runPasswordCommand(*dirOverride, args[1])
			default:
				err = runPasswordCommand(*dirOverride, "")
			}
		case server.SFTPServerCommand:
			// Internal: started by the server for each SFTP session.
			err = server.ServeSFTPStdio()
		default:
			fmt.Fprintf(os.Stderr, "sshole: unknown command %q\n", args[0])
			usage()
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "sshole:", err)
			os.Exit(1)
		}
		return
	}

	slog.Info("sshole starting", "version", version, "pid", os.Getpid())
	if err := svc.RunOrService(serviceName, func(ctx context.Context) error {
		return runServer(ctx, *dirOverride, *listenOverride)
	}); err != nil {
		log.Fatalf("sshole: %v", err)
	}
	slog.Info("RunOrService returned nil — process exiting cleanly")
}

func usage() {
	fmt.Fprint(os.Stderr, `usage:
  sshole [-dir path] [-listen host:port]                         run the server
  sshole [-dir path] [-listen host:port] svc install             install as a service (flags are kept)
  sshole svc uninstall|start|stop                                manage the service
  sshole [-dir path] password [password]                         set the login password
                                                                 (read from stdin if omitted)
  sshole [-dir path] password -d                                 delete the login password
  sshole -version                                                print the version
`)
}

func runPasswordCommand(dirOverride, password string) error {
	if password == "" {
		var err error
		if password, err = readPassword(); err != nil {
			return err
		}
	}
	dir := config.Dir(dirOverride)
	if err := config.SetPassword(dir, password); err != nil {
		return err
	}
	fmt.Printf("sshole: password updated in %s; restart sshole for it to take effect\n", dir)
	return nil
}

// readPassword reads a new password from stdin. On a terminal it prompts
// twice without echoing; otherwise (e.g. piped input) it reads the first line.
func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("read password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	prompt := func(msg string) (string, error) {
		fmt.Fprint(os.Stderr, msg)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		return string(b), nil
	}
	password, err := prompt("New password: ")
	if err != nil || password == "" {
		return password, err
	}
	confirm, err := prompt("Retype new password: ")
	if err != nil {
		return "", err
	}
	if password != confirm {
		return "", errors.New("passwords do not match")
	}
	return password, nil
}

func runClearPasswordCommand(dirOverride string) error {
	dir := config.Dir(dirOverride)
	if err := config.ClearPassword(dir); err != nil {
		return err
	}
	fmt.Printf("sshole: password deleted in %s; password login is disabled after restart\n", dir)
	if authorizedKeys, err := keys.LoadAuthorizedKeys(dir); err == nil && len(authorizedKeys) == 0 {
		fmt.Fprintf(os.Stderr, "sshole: warning: %s has no public keys; sshole won't start until a password or key is added\n",
			filepath.Join(dir, "authorized_keys"))
	}
	return nil
}

func runSvcCommand(cmd, dirOverride, listenOverride string) error {
	switch cmd {
	case "install":
		// The service starts with its own working directory (and without
		// this shell's environment), so the config directory must be
		// resolved to an absolute path now and always passed explicitly.
		abs, err := filepath.Abs(config.Dir(dirOverride))
		if err != nil {
			return fmt.Errorf("resolve -dir: %w", err)
		}
		args := []string{"-dir", abs}
		if listenOverride != "" {
			args = append(args, "-listen", listenOverride)
		}
		return svc.Install(serviceName, serviceDisplayName, serviceDescription, args...)
	case "uninstall":
		return svc.Uninstall(serviceName)
	case "start":
		return svc.Start(serviceName)
	case "stop":
		return svc.Stop(serviceName)
	default:
		usage()
		return fmt.Errorf("unknown svc command %q", cmd)
	}
}

func runServer(ctx context.Context, dirOverride, listenOverride string) error {
	dir := config.Dir(dirOverride)

	cfg, err := config.Load(dir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if listenOverride != "" {
		cfg.Listen = listenOverride
	}

	authorizedKeys, err := keys.LoadAuthorizedKeys(dir)
	if err != nil {
		return fmt.Errorf("load authorized_keys: %w", err)
	}
	if cfg.PasswordHash == "" && len(authorizedKeys) == 0 {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
		return fmt.Errorf(`no login method configured in %s; either:
  - set a password:    sshole -dir %q password
  - add public keys to %s`, dir, dir, filepath.Join(dir, "authorized_keys"))
	}

	hostKey, err := keys.LoadOrGenerateHostKey(dir)
	if err != nil {
		return fmt.Errorf("load host key: %w", err)
	}

	workDir, err := config.ResolveWorkDir(dir, cfg.WorkDir)
	if err != nil {
		if cfg.WorkDir != "" {
			return fmt.Errorf("workDir %q in config.json: %w", cfg.WorkDir, err)
		}
		log.Printf("sshole: home directory unavailable (%v); sessions start in the server's working directory", err)
		workDir = ""
	}

	log.Printf("sshole: config directory: %s", dir)
	if workDir != "" {
		log.Printf("sshole: session working directory: %s", workDir)
	}
	if cfg.PasswordHash != "" {
		log.Printf("sshole: password login enabled")
	}
	log.Printf("sshole: %d authorized public key(s) loaded", len(authorizedKeys))

	sshConfig := server.BuildSSHConfig(hostKey, authorizedKeys, cfg)
	return server.New(cfg.Listen, sshConfig, workDir).Run(ctx)
}

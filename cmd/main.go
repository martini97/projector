package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"syscall"

	"projector/internal/log"
	"projector/internal/opts"
	"projector/internal/projector"
)

type ProjectorOpts struct {
	Pwd        string
	ConfigPath string
	Arguments  []string
	Verbosity  int
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Projector - Manage project-specific configuration values\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS] <operation> [arguments]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Operations:\n")
		fmt.Fprintf(os.Stderr, "  print|p      <key>            Print the value for a key\n")
		fmt.Fprintf(os.Stderr, "  add|a        <key> <value>    Add or update a key-value pair\n")
		fmt.Fprintf(os.Stderr, "  remove|rm|r  <key>            Remove a key\n\n")
		fmt.Fprintf(os.Stderr, "  exec|e       <key> <args...>  Execute key with args\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s print mykey\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -v print mykey\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s add mykey \"my value\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -p /path/to/project add mykey value\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s remove mykey\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s exec mykey\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s exec mykey arg0 arg1\n", os.Args[0])
	}
}

func main() {
	verbose := flag.Bool("v", false, "enable verbose output (info level)")
	veryVerbose := flag.Bool("vv", false, "enable verbose output (debug level)")
	pwd := flag.String("p", "", "override the project pwd (default $PWD)")
	configPath := flag.String("c", "", "override the config path (default $XDG_CONFIG_DIR/projector/config.json)")
	flag.Parse()

	if len(flag.Args()) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	provider := &opts.OsPathProvider{}
	opts, err := opts.New(*pwd, *configPath, flag.Args(), *verbose, *veryVerbose, provider)
	if err != nil {
		slog.Error("failed to parse opts", "error", err)
		os.Exit(1)
	}

	handler := log.NewColoredHandler(os.Stderr, &slog.HandlerOptions{Level: opts.LogLevel()})
	slog.SetDefault(slog.New(handler))
	slog.Info("projector started")
	slog.Debug("parsed opts", "opts", opts)

	cfg, err := projector.NewProjectorCfg(opts)
	if err != nil {
		slog.Error("failed to build projector config", "opts", opts, "error", err)
		os.Exit(1)
	}

	slog.Debug("parsed projector config", "config", cfg)

	prj, err := projector.FromConfig(cfg, projector.OsFileSystem{})
	if err != nil {
		slog.Error("failed to build projector", "config", cfg, "error", err)
		os.Exit(1)
	}

	slog.Info("executing operation", "operation", cfg.Operation)

	switch cfg.Operation {
	case projector.Add:
		if len(cfg.Arguments) < 2 {
			slog.Error("`add` operation received invalid arguments", "got", cfg.Arguments, "expected", "<key> <values...>")
			os.Exit(1)
		}

		key := cfg.Arguments[0]
		value := strings.Join(cfg.Arguments[1:], " ")
		slog.Debug("setting values", "pwd", cfg.Pwd, "key", key, "value", value)

		prj.SetValue(key, value)
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector config", "error", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Remove:
		// TODO: should remove take only one key or should we allow the user to delete multiples keys at once?
		if len(cfg.Arguments) != 1 {
			slog.Error("`remove` operation received invalid arguments", "got", cfg.Arguments, "expected", "<key>")
			os.Exit(1)
		}

		prj.RemoveValue(cfg.Arguments[0])
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector config", "error", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Print:
		if len(cfg.Arguments) != 1 {
			slog.Error("`print` operation received invalid arguments", "got", cfg.Arguments, "expected", "<key>")
			os.Exit(1)
		}

		value, found := prj.GetValue(cfg.Arguments[0])
		if found {
			fmt.Fprintf(os.Stdout, "%s\n", value)
		} else {
			slog.Warn("`print` operation failed to find value", "key", cfg.Arguments[0])
		}

	case projector.Exec:
		if len(cfg.Arguments) < 1 {
			slog.Error("`exec` operation received invalid arguments", "got", cfg.Arguments, "expected", "<key> [<args...>]")
			os.Exit(1)
		}

		key := cfg.Arguments[0]
		command, found := prj.GetValue(key)
		if !found {
			slog.Warn("`exec` operation could not find command", "key", key)
		} else if command == "" {
			slog.Warn("`exec` operation found empty command", "key", key, "command", command)
		}

		for _, arg := range cfg.Arguments[1:] {
			command += " " + arg
		}

		shell := os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/sh"
		}

		args := []string{shell, "-c", command}
		slog.Debug("`exec` operation starting execution", "args", args)
		if err := syscall.Exec(shell, args, os.Environ()); err != nil {
			slog.Error("`exec` operation failed", "command", command, "error", err)
		}

	}

	slog.Debug("projector completed")
}

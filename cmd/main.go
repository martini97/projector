package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"projector/internal/opts"
	"projector/internal/projector"
)

type ProjectorOpts struct {
	Pwd        string
	ConfigPath string
	Arguments  []string
	Verbosity  int
}

func main() {
	verbose := flag.Bool("v", false, "")
	veryVerbose := flag.Bool("vv", false, "verbosity level (-v=info, -vv=debug)")
	pwd := flag.String("p", "", "override the project pwd (default $PWD)")
	configPath := flag.String("c", "", "override the config path (default $XDG_CONFIG_DIR/projector/config.json)")
	flag.Parse()

	provider := &opts.OsPathProvider{}
	opts, err := opts.New(*pwd, *configPath, flag.Args(), *verbose, *veryVerbose, provider)
	if err != nil {
		slog.Error("failed to parse opts", "error", err)
		fmt.Fprintf(os.Stderr, "failed to parse opts: %v\n", err)
		os.Exit(1)
	}

	slog.SetLogLoggerLevel(opts.LogLevel())
	slog.Info("projector started")
	slog.Debug("parsed opts", "opts", opts)

	cfg, err := projector.NewProjectorCfg(opts)
	if err != nil {
		slog.Error("failed to build projector config", "error", err)
		fmt.Fprintf(os.Stderr, "failed to build projector config: %v\n", err)
		os.Exit(1)
	}

	slog.Debug("parsed projector config", "config", cfg)

	prj, err := projector.FromConfig(cfg, projector.OsFileSystem{})
	if err != nil {
		slog.Error("failed to build projector", "error", err)
		fmt.Fprintf(os.Stderr, "failed to build projector: %v\n", err)
		os.Exit(1)
	}

	slog.Info("executing operation", "operation", cfg.Operation)

	switch cfg.Operation {
	case projector.Add:
		if len(cfg.Arguments) < 2 {
			slog.Error("invalid args for add operation", "args", cfg.Arguments)
			fmt.Fprintf(os.Stderr, "missing arguments for add operation, provide <key> <values...>")
			os.Exit(1)
		}

		key := cfg.Arguments[0]
		value := strings.Join(cfg.Arguments[1:], " ")
		slog.Debug("setting values", "pwd", cfg.Pwd, "key", key, "value", value)

		prj.SetValue(key, value)
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector", "error", err)
			fmt.Fprintf(os.Stderr, "failed to save: %v\n", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Remove:
		// TODO: should remove take only one key or should we allow the user to delete multiples keys at once?
		if len(cfg.Arguments) != 1 {
			slog.Error("invalid args for remove operation", "args", cfg.Arguments)
			fmt.Fprintf(os.Stderr, "remove operation takes only one argument, received %d", len(cfg.Arguments))
			os.Exit(1)
		}

		prj.RemoveValue(cfg.Arguments[0])
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector", "error", err)
			fmt.Fprintf(os.Stderr, "failed to save: %v\n", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Print:
		if len(cfg.Arguments) != 1 {
			slog.Error("invalid args for print operation", "args", cfg.Arguments)
			fmt.Fprintf(os.Stderr, "print operation takes only one argument, received %d", len(cfg.Arguments))
			os.Exit(1)
		}

		value, found := prj.GetValue(cfg.Arguments[0])
		if found {
			fmt.Fprint(os.Stdout, value)
		} else {
			slog.Warn("value not found", "key", cfg.Arguments[0])
			fmt.Fprintf(os.Stderr, "could not find value for '%v'\n", cfg.Arguments[0])
		}
	}

	slog.Debug("projector completed")
}

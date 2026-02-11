package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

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
		prj.SetValue(cfg.Arguments[0], cfg.Arguments[1])
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector", "error", err)
			fmt.Fprintf(os.Stderr, "failed to save: %v\n", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Remove:
		prj.RemoveValue(cfg.Arguments[0])
		if err := prj.Save(); err != nil {
			slog.Error("failed to save projector", "error", err)
			fmt.Fprintf(os.Stderr, "failed to save: %v\n", err)
			os.Exit(1)
		}
		slog.Info("config saved successfully")

	case projector.Print:
		value, found := prj.GetValue(cfg.Arguments[0])
		if found {
			fmt.Fprint(os.Stdout, value)
		} else {
			slog.Warn("value not found", "key", cfg.Arguments[0])
			fmt.Fprintf(os.Stderr, "could not find value for '%v'", cfg.Arguments[0])
		}
	}

	slog.Debug("projector completed")
}

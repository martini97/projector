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

	provider := &opts.RealOsDataProvider{}
	opts, err := opts.New(*pwd, *configPath, flag.Args(), *verbose, *veryVerbose, provider)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse opts: %v\n", err)
		os.Exit(1)
	}

	slog.SetLogLoggerLevel(opts.LogLevel())
	slog.Debug("parsed opts", "opts", opts)

	cfg, err := projector.NewProjectorCfg(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to build projector config: %v\n", err)
		os.Exit(1)
	}

	slog.Debug("parsed projector config", "config", cfg)
}

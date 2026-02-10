package opts

import (
	"fmt"
	"path/filepath"
)

func New(pwd, configPath string, args []string, verbose, veryVerbose bool, provider OsDataProvider) (*ProjectorOpts, error) {
	verbosity := 0
	if veryVerbose {
		verbosity = 2
	} else if verbose {
		verbosity = 1
	}

	opts := &ProjectorOpts{
		Pwd:        pwd,
		ConfigPath: configPath,
		Arguments:  args,
		Verbosity:  verbosity,
		provider:   provider,
	}

	if opts.Pwd == "" {
		cwd, err := provider.GetPwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get pwd: %v", err)
		}
		opts.Pwd = cwd
	}

	if opts.ConfigPath == "" {
		userConfigDir, err := provider.GetUserConfigDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get user config dir: %v", err)
		}
		opts.ConfigPath = filepath.Join(userConfigDir, "projector", "config.json")
	}

	return opts, nil
}

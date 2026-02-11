package opts

import (
	"log/slog"
	"os"
)

type OsDataProvider interface {
	GetPwd() (string, error)
	GetUserConfigDir() (string, error)
}

type RealOsDataProvider struct{}

func (RealOsDataProvider) GetPwd() (string, error) {
	return os.Getwd()
}

func (RealOsDataProvider) GetUserConfigDir() (string, error) {
	return os.UserConfigDir()
}

type ProjectorOpts struct {
	Pwd        string
	ConfigPath string
	Arguments  []string
	Verbosity  int

	provider OsDataProvider
}

func (o *ProjectorOpts) LogLevel() slog.Level {
	return slog.Level(4 - 4*o.Verbosity)
}

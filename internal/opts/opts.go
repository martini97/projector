package opts

import (
	"log/slog"
	"os"
)

type PathProvider interface {
	GetPwd() (string, error)
	GetUserConfigDir() (string, error)
}

type OsPathProvider struct{}

func (OsPathProvider) GetPwd() (string, error) {
	return os.Getwd()
}

func (OsPathProvider) GetUserConfigDir() (string, error) {
	return os.UserConfigDir()
}

type ProjectorOpts struct {
	Pwd        string
	ConfigPath string
	Arguments  []string
	Verbosity  int

	provider PathProvider
}

func (o *ProjectorOpts) LogLevel() slog.Level {
	return slog.Level(4 - 4*o.Verbosity)
}

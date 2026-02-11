package projector

import "os"

type FileSystem interface {
	Stat(path string) (os.FileInfo, error)
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
	MkdirAll(path string, perm os.FileMode) error
	IsNotExist(err error) bool
}

type OsFileSystem struct{}

func (OsFileSystem) Stat(path string) (os.FileInfo, error)        { return os.Stat(path) }
func (OsFileSystem) ReadFile(path string) ([]byte, error)         { return os.ReadFile(path) }
func (OsFileSystem) MkdirAll(path string, perm os.FileMode) error { return os.MkdirAll(path, perm) }
func (OsFileSystem) IsNotExist(err error) bool                    { return os.IsNotExist(err) }
func (OsFileSystem) WriteFile(path string, data []byte, perm os.FileMode) error {
	return os.WriteFile(path, data, perm)
}

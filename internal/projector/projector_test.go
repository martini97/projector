package projector

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

type mockFileInfo struct{}

func (m mockFileInfo) Name() string       { return "" }
func (m mockFileInfo) Size() int64        { return 0 }
func (m mockFileInfo) Mode() os.FileMode  { return 0 }
func (m mockFileInfo) ModTime() time.Time { return time.Time{} }
func (m mockFileInfo) IsDir() bool        { return false }
func (m mockFileInfo) Sys() any           { return nil }

type mockFileSystem struct {
	statFunc       func(path string) (os.FileInfo, error)
	readFileFunc   func(path string) ([]byte, error)
	writeFileFunc  func(path string, data []byte, perm os.FileMode) error
	mkdirAllFunc   func(path string, perm os.FileMode) error
	isNotExistFunc func(err error) bool
	writtenFiles   map[string][]byte
}

func newMockFileSystem() *mockFileSystem {
	return &mockFileSystem{
		writtenFiles: make(map[string][]byte),
		isNotExistFunc: func(err error) bool {
			return errors.Is(err, os.ErrNotExist)
		},
	}
}

func (m *mockFileSystem) Stat(path string) (os.FileInfo, error) {
	if m.statFunc != nil {
		return m.statFunc(path)
	}
	return nil, os.ErrNotExist
}

func (m *mockFileSystem) ReadFile(path string) ([]byte, error) {
	if m.readFileFunc != nil {
		return m.readFileFunc(path)
	}
	return nil, os.ErrNotExist
}

func (m *mockFileSystem) WriteFile(path string, data []byte, perm os.FileMode) error {
	m.writtenFiles[path] = data
	if m.writeFileFunc != nil {
		return m.writeFileFunc(path, data, perm)
	}
	return nil
}

func (m *mockFileSystem) MkdirAll(path string, perm os.FileMode) error {
	if m.mkdirAllFunc != nil {
		return m.mkdirAllFunc(path, perm)
	}
	return nil
}

func (m *mockFileSystem) IsNotExist(err error) bool {
	if m.isNotExistFunc != nil {
		return m.isNotExistFunc(err)
	}
	return false
}

func TestProjector_GetValue(t *testing.T) {
	tests := []struct {
		name      string
		config    *ProjectorCfg
		data      ProjectorData
		key       string
		wantValue string
		wantFound bool
	}{
		{
			name:   "value_in_current_dir",
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "current_value"},
				},
			},
			key:       "key",
			wantValue: "current_value",
			wantFound: true,
		},
		{
			name:   "value_in_parent_dir",
			config: &ProjectorCfg{Pwd: "/home/user/project/subdir"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "parent_value"},
				},
			},
			key:       "key",
			wantValue: "parent_value",
			wantFound: true,
		},
		{
			name:   "value_in_grandparent_dir",
			config: &ProjectorCfg{Pwd: "/home/user/project/a/b/c"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "grandparent_value"},
				},
			},
			key:       "key",
			wantValue: "grandparent_value",
			wantFound: true,
		},
		{
			name:   "value_not_found",
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"other_key": "value"},
				},
			},
			key:       "missing_key",
			wantValue: "",
			wantFound: false,
		},
		{
			name:      "empty_data",
			config:    &ProjectorCfg{Pwd: "/home/user/project"},
			data:      ProjectorData{},
			key:       "key",
			wantValue: "",
			wantFound: false,
		},
		{
			name:   "child_overrides_parent",
			config: &ProjectorCfg{Pwd: "/home/user/project/subdir"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project":        {"key": "parent_value"},
					"/home/user/project/subdir": {"key": "child_value"},
				},
			},
			key:       "key",
			wantValue: "child_value",
			wantFound: true,
		},
		{
			name:   "stops_at_root",
			config: &ProjectorCfg{Pwd: "/a/b/c"},
			data: ProjectorData{
				Projector: Lookup{
					"/": {"key": "root_value"},
				},
			},
			key:       "key",
			wantValue: "root_value",
			wantFound: true,
		},
		{
			name:   "different_keys_same_path",
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key1": "value1", "key2": "value2"},
				},
			},
			key:       "key2",
			wantValue: "value2",
			wantFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Projector{
				data:   tt.data,
				config: tt.config,
				fs:     newMockFileSystem(),
			}

			gotValue, gotFound := p.GetValue(tt.key)

			if gotValue != tt.wantValue {
				t.Errorf("GetValue() value = %q, want %q", gotValue, tt.wantValue)
			}
			if gotFound != tt.wantFound {
				t.Errorf("GetValue() found = %v, want %v", gotFound, tt.wantFound)
			}
		})
	}
}

func TestProjector_SetValue(t *testing.T) {
	tests := []struct {
		name         string
		initialData  ProjectorData
		config       *ProjectorCfg
		key          string
		value        string
		expectedData ProjectorData
	}{
		{
			name:         "set_new_key_in_empty_projector",
			initialData:  ProjectorData{Projector: Lookup{}},
			config:       &ProjectorCfg{Pwd: "/home/user/project"},
			key:          "key",
			value:        "value",
			expectedData: ProjectorData{Projector: Lookup{"/home/user/project": {"key": "value"}}},
		},
		{
			name: "update_existing_key",
			initialData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "old_value"},
				},
			},
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			key:    "key",
			value:  "new_value",
			expectedData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "new_value"},
				},
			},
		},
		{
			name: "add_second_key",
			initialData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key1": "value1"},
				},
			},
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			key:    "key2",
			value:  "value2",
			expectedData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key1": "value1", "key2": "value2"},
				},
			},
		},
		{
			name: "set_in_different_project",
			initialData: ProjectorData{
				Projector: Lookup{
					"/other/project": {"key": "other_value"},
				},
			},
			config: &ProjectorCfg{Pwd: "/home/user/project"},
			key:    "key",
			value:  "value",
			expectedData: ProjectorData{
				Projector: Lookup{
					"/other/project":     {"key": "other_value"},
					"/home/user/project": {"key": "value"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Projector{
				data:   tt.initialData,
				config: tt.config,
				fs:     newMockFileSystem(),
			}

			p.SetValue(tt.key, tt.value)

			gotProject, ok := p.data.Projector[tt.config.Pwd]
			if !ok {
				t.Fatalf("project for pwd %q not found", tt.config.Pwd)
			}

			if gotProject[tt.key] != tt.value {
				t.Errorf("SetValue() project[%q] = %q, want %q", tt.key, gotProject[tt.key], tt.value)
			}
		})
	}
}

func TestProjector_RemoveValue(t *testing.T) {
	tests := []struct {
		name         string
		initialData  ProjectorData
		config       *ProjectorCfg
		key          string
		shouldExist  bool
		expectedData ProjectorData
	}{
		{
			name: "remove_existing_key",
			initialData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "value", "other": "other_value"},
				},
			},
			config:      &ProjectorCfg{Pwd: "/home/user/project"},
			key:         "key",
			shouldExist: false,
		},
		{
			name: "remove_nonexistent_key",
			initialData: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"other": "value"},
				},
			},
			config:      &ProjectorCfg{Pwd: "/home/user/project"},
			key:         "missing_key",
			shouldExist: false,
		},
		{
			name:        "remove_from_nonexistent_project",
			initialData: ProjectorData{Projector: Lookup{}},
			config:      &ProjectorCfg{Pwd: "/home/user/project"},
			key:         "key",
			shouldExist: false,
		},
		{
			name: "only_removes_from_current_project",
			initialData: ProjectorData{
				Projector: Lookup{
					"/home/user/project":        {"key": "current_value"},
					"/home/user/project/subdir": {"key": "subdir_value"},
				},
			},
			config:      &ProjectorCfg{Pwd: "/home/user/project/subdir"},
			key:         "key",
			shouldExist: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Projector{
				data:   tt.initialData,
				config: tt.config,
				fs:     newMockFileSystem(),
			}

			p.RemoveValue(tt.key)

			if proj, ok := p.data.Projector[tt.config.Pwd]; ok {
				if _, exists := proj[tt.key]; exists {
					t.Errorf("RemoveValue() key %q should not exist but it does", tt.key)
				}
			}
		})
	}
}

func TestProjector_Save(t *testing.T) {
	tests := []struct {
		name          string
		config        *ProjectorCfg
		data          ProjectorData
		mkdirAllErr   error
		writeFileErr  error
		wantErr       bool
		wantErrSubstr string
	}{
		{
			name:   "save_success",
			config: &ProjectorCfg{ConfigPath: "/config/projector.json"},
			data: ProjectorData{
				Projector: Lookup{
					"/home/user/project": {"key": "value"},
				},
			},
			wantErr: false,
		},
		{
			name:          "mkdir_fails",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			data:          ProjectorData{Projector: Lookup{}},
			mkdirAllErr:   errors.New("permission denied"),
			wantErr:       true,
			wantErrSubstr: "failed to create config directory",
		},
		{
			name:          "write_fails",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			data:          ProjectorData{Projector: Lookup{}},
			writeFileErr:  errors.New("disk full"),
			wantErr:       true,
			wantErrSubstr: "failed to write projector data",
		},
		{
			name:    "save_empty_data",
			config:  &ProjectorCfg{ConfigPath: "/config/projector.json"},
			data:    ProjectorData{Projector: Lookup{}},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockFS := newMockFileSystem()
			mockFS.mkdirAllFunc = func(path string, perm os.FileMode) error {
				return tt.mkdirAllErr
			}
			mockFS.writeFileFunc = func(path string, data []byte, perm os.FileMode) error {
				return tt.writeFileErr
			}

			p := &Projector{
				data:   tt.data,
				config: tt.config,
				fs:     mockFS,
			}

			err := p.Save()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErrSubstr != "" && !strings.Contains(err.Error(), tt.wantErrSubstr) {
					t.Errorf("error = %q, want substring %q", err.Error(), tt.wantErrSubstr)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}

				if len(mockFS.writtenFiles) == 0 {
					t.Error("expected file to be written")
				}

				for path, data := range mockFS.writtenFiles {
					var savedData ProjectorData
					if err := json.Unmarshal(data, &savedData); err != nil {
						t.Errorf("failed to unmarshal saved data: %v", err)
					}
					if len(savedData.Projector) != len(tt.data.Projector) {
						t.Errorf("saved %d projects, want %d", len(savedData.Projector), len(tt.data.Projector))
					}
					_ = path
				}
			}
		})
	}
}

func TestFromConfig(t *testing.T) {
	tests := []struct {
		name          string
		config        *ProjectorCfg
		fileExists    bool
		fileContent   []byte
		readFileErr   error
		wantErr       bool
		wantErrSubstr string
		wantEmptyData bool
	}{
		{
			name:        "load_existing_config",
			config:      &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:  true,
			fileContent: []byte(`{"projector":{"/home/user/project":{"key":"value"}}}`),
			wantErr:     false,
		},
		{
			name:          "file_not_exists_creates_default",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:    false,
			wantErr:       false,
			wantEmptyData: true,
		},
		{
			name:          "read_file_error",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:    true,
			readFileErr:   errors.New("permission denied"),
			wantErr:       true,
			wantErrSubstr: "failed to read projector config",
		},
		{
			name:          "invalid_json",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:    true,
			fileContent:   []byte(`{invalid json}`),
			wantErr:       true,
			wantErrSubstr: "failed to unmarshall projector config",
		},
		{
			name:          "empty_json_object",
			config:        &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:    true,
			fileContent:   []byte(`{}`),
			wantErr:       false,
			wantEmptyData: true,
		},
		{
			name:        "complex_nested_data",
			config:      &ProjectorCfg{ConfigPath: "/config/projector.json"},
			fileExists:  true,
			fileContent: []byte(`{"projector":{"/a":{"k1":"v1"},"/a/b":{"k2":"v2"},"/a/b/c":{"k3":"v3"}}}`),
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockFS := newMockFileSystem()
			mockFS.statFunc = func(path string) (os.FileInfo, error) {
				if tt.fileExists {
					return mockFileInfo{}, nil
				}
				return nil, os.ErrNotExist
			}
			mockFS.readFileFunc = func(path string) ([]byte, error) {
				if tt.readFileErr != nil {
					return nil, tt.readFileErr
				}
				return tt.fileContent, nil
			}

			p, err := FromConfig(tt.config, mockFS)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.wantErrSubstr != "" && !strings.Contains(err.Error(), tt.wantErrSubstr) {
					t.Errorf("error = %q, want substring %q", err.Error(), tt.wantErrSubstr)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if p == nil {
					t.Fatal("expected projector, got nil")
				}

				if p.config != tt.config {
					t.Error("projector config pointer mismatch")
				}

				if tt.wantEmptyData {
					if len(p.data.Projector) != 0 {
						t.Errorf("expected empty projector data, got %d projects", len(p.data.Projector))
					}
				} else if tt.fileExists && len(p.data.Projector) == 0 {
					t.Error("expected non-empty projector data")
				}
			}
		})
	}
}

func TestProjector_GetValue_EdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		config    *ProjectorCfg
		data      ProjectorData
		key       string
		wantValue string
		wantFound bool
	}{
		{
			name:      "empty_key",
			config:    &ProjectorCfg{Pwd: "/home/user/project"},
			data:      ProjectorData{Projector: Lookup{"/home/user/project": {"": "empty_key_value"}}},
			key:       "",
			wantValue: "empty_key_value",
			wantFound: true,
		},
		{
			name:      "empty_value",
			config:    &ProjectorCfg{Pwd: "/home/user/project"},
			data:      ProjectorData{Projector: Lookup{"/home/user/project": {"key": ""}}},
			key:       "key",
			wantValue: "",
			wantFound: true,
		},
		{
			name:      "root_directory",
			config:    &ProjectorCfg{Pwd: "/"},
			data:      ProjectorData{Projector: Lookup{"/": {"key": "root_value"}}},
			key:       "key",
			wantValue: "root_value",
			wantFound: true,
		},
		{
			name:      "unicode_paths_and_values",
			config:    &ProjectorCfg{Pwd: "/用户/项目"},
			data:      ProjectorData{Projector: Lookup{"/用户/项目": {"键": "值"}}},
			key:       "键",
			wantValue: "值",
			wantFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Projector{
				data:   tt.data,
				config: tt.config,
				fs:     newMockFileSystem(),
			}

			gotValue, gotFound := p.GetValue(tt.key)

			if gotValue != tt.wantValue {
				t.Errorf("GetValue() value = %q, want %q", gotValue, tt.wantValue)
			}
			if gotFound != tt.wantFound {
				t.Errorf("GetValue() found = %v, want %v", gotFound, tt.wantFound)
			}
		})
	}
}

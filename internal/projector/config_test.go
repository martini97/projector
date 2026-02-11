package projector

import (
	"strings"
	"testing"

	"projector/internal/opts"
)

func TestOperationString(t *testing.T) {
	tests := []struct {
		name     string
		op       Operation
		expected string
	}{
		{"print", Print, "print"},
		{"add", Add, "add"},
		{"remove", Remove, "remove"},
		{"unknown", Operation(99), "unknown"},
		{"negative", Operation(-1), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.op.String()
			if got != tt.expected {
				t.Errorf("Operation(%d).String() = %q, want %q", tt.op, got, tt.expected)
			}
		})
	}
}

func TestNewProjectorCfg_Success(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantOp   Operation
		wantArgs []string
	}{
		{"print_full", []string{"print"}, Print, []string{}},
		{"print_short", []string{"p"}, Print, []string{}},
		{"add_full", []string{"add", "key", "value"}, Add, []string{"key", "value"}},
		{"add_short", []string{"a", "k"}, Add, []string{"k"}},
		{"remove_full", []string{"remove", "key"}, Remove, []string{"key"}},
		{"remove_short_r", []string{"r", "k"}, Remove, []string{"k"}},
		{"remove_short_rm", []string{"rm", "k"}, Remove, []string{"k"}},
		{"many_args", []string{"p", "a", "b", "c", "d"}, Print, []string{"a", "b", "c", "d"}},
		{"single_arg", []string{"print"}, Print, []string{}},
		{"two_args", []string{"add", "key"}, Add, []string{"key"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &opts.ProjectorOpts{
				Pwd:        "/test/pwd",
				ConfigPath: "/test/config.json",
				Arguments:  tt.args,
			}

			cfg, err := NewProjectorCfg(opts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.Operation != tt.wantOp {
				t.Errorf("Operation = %v, want %v", cfg.Operation, tt.wantOp)
			}

			if len(cfg.Arguments) != len(tt.wantArgs) {
				t.Errorf("len(Arguments) = %d, want %d", len(cfg.Arguments), len(tt.wantArgs))
			} else {
				for i := range tt.wantArgs {
					if cfg.Arguments[i] != tt.wantArgs[i] {
						t.Errorf("Arguments[%d] = %q, want %q", i, cfg.Arguments[i], tt.wantArgs[i])
					}
				}
			}

			if cfg.Pwd != opts.Pwd {
				t.Errorf("Pwd = %q, want %q", cfg.Pwd, opts.Pwd)
			}

			if cfg.ConfigPath != opts.ConfigPath {
				t.Errorf("ConfigPath = %q, want %q", cfg.ConfigPath, opts.ConfigPath)
			}
		})
	}
}

func TestNewProjectorCfg_Errors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantErrSub string
	}{
		{"empty_args", []string{}, "missing operation"},
		{"unknown_operation", []string{"delete"}, "unknown operation"},
		{"case_sensitive", []string{"PRINT"}, "unknown operation"},
		{"special_chars", []string{"pr!nt"}, "unknown operation"},
		{"numeric", []string{"123"}, "unknown operation"},
		{"empty_string", []string{""}, "unknown operation"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &opts.ProjectorOpts{
				Pwd:        "/test",
				ConfigPath: "/test/config.json",
				Arguments:  tt.args,
			}

			_, err := NewProjectorCfg(opts)
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tt.wantErrSub)
			}
		})
	}
}

func TestNewProjectorCfg_LargeArgs(t *testing.T) {
	args := make([]string, 1001)
	args[0] = "print"
	for i := 1; i < len(args); i++ {
		args[i] = "arg"
	}

	opts := &opts.ProjectorOpts{
		Pwd:        "/test",
		ConfigPath: "/test/config.json",
		Arguments:  args,
	}

	cfg, err := NewProjectorCfg(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.Arguments) != 1000 {
		t.Errorf("len(Arguments) = %d, want 1000", len(cfg.Arguments))
	}
}

func TestNewProjectorCfg_EmptyArgumentsNotNil(t *testing.T) {
	opts := &opts.ProjectorOpts{
		Pwd:        "/test",
		ConfigPath: "/test/config.json",
		Arguments:  []string{"print"},
	}

	cfg, err := NewProjectorCfg(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Arguments == nil {
		t.Error("Arguments should not be nil for single operation arg")
	}

	if len(cfg.Arguments) != 0 {
		t.Errorf("len(Arguments) = %d, want 0", len(cfg.Arguments))
	}
}

func TestNewProjectorCfg_PreservesOptsFields(t *testing.T) {
	tests := []struct {
		name string
		pwd  string
		path string
	}{
		{"typical", "/home/user/projects", "/home/user/.config/projector/config.json"},
		{"with_spaces", "/path with spaces", "/config with spaces.json"},
		{"unicode", "/用户/项目", "/配置/投影仪.json"},
		{"empty_strings", "", ""},
		{"relative", "./relative", "../config.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &opts.ProjectorOpts{
				Pwd:        tt.pwd,
				ConfigPath: tt.path,
				Arguments:  []string{"print"},
			}

			cfg, err := NewProjectorCfg(opts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.Pwd != tt.pwd {
				t.Errorf("Pwd = %q, want %q", cfg.Pwd, tt.pwd)
			}

			if cfg.ConfigPath != tt.path {
				t.Errorf("ConfigPath = %q, want %q", cfg.ConfigPath, tt.path)
			}
		})
	}
}

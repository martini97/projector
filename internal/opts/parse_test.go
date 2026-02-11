package opts

import (
	"errors"
	"testing"
)

type mockProvider struct {
	pwd           string
	pwdErr        error
	userConfigDir string
	userConfigErr error
}

func (m mockProvider) GetPwd() (string, error) {
	return m.pwd, m.pwdErr
}

func (m mockProvider) GetUserConfigDir() (string, error) {
	return m.userConfigDir, m.userConfigErr
}

func TestNewWithExplicitPwd(t *testing.T) {
	provider := mockProvider{pwd: "/mock/cwd"}
	opts, err := New("/explicit/pwd", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Pwd != "/explicit/pwd" {
		t.Errorf("expected pwd /explicit/pwd, got %s", opts.Pwd)
	}
}

func TestNewWithEmptyPwdUsesProvider(t *testing.T) {
	provider := mockProvider{pwd: "/mock/cwd"}
	opts, err := New("", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Pwd != "/mock/cwd" {
		t.Errorf("expected pwd /mock/cwd, got %s", opts.Pwd)
	}
}

func TestNewWithPwdProviderError(t *testing.T) {
	provider := mockProvider{pwdErr: errors.New("permission denied")}
	_, err := New("", "", nil, false, false, provider)
	if err == nil {
		t.Fatal("expected error when provider fails")
	}
	if err.Error() != "failed to get pwd: permission denied" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewWithExplicitConfigPath(t *testing.T) {
	provider := mockProvider{userConfigDir: "/mock/config"}
	opts, err := New("/pwd", "/custom/config.json", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.ConfigPath != "/custom/config.json" {
		t.Errorf("expected config path /custom/config.json, got %s", opts.ConfigPath)
	}
}

func TestNewWithEmptyConfigPathUsesDefault(t *testing.T) {
	provider := mockProvider{userConfigDir: "/home/user/.config"}
	opts, err := New("/pwd", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "/home/user/.config/projector/config.json"
	if opts.ConfigPath != expected {
		t.Errorf("expected config path %s, got %s", expected, opts.ConfigPath)
	}
}

func TestNewWithConfigPathProviderError(t *testing.T) {
	provider := mockProvider{
		pwd:           "/pwd",
		userConfigErr: errors.New("no config dir"),
	}
	_, err := New("/pwd", "", nil, false, false, provider)
	if err == nil {
		t.Fatal("expected error when provider fails")
	}
	if err.Error() != "failed to get user config dir: no config dir" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestNewVerbosityLevels(t *testing.T) {
	tests := []struct {
		name        string
		verbose     bool
		veryVerbose bool
		expected    int
	}{
		{"none", false, false, 0},
		{"verbose", true, false, 1},
		{"very verbose", false, true, 2},
		{"both (very takes precedence)", true, true, 2},
	}

	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := New("", "", nil, tt.verbose, tt.veryVerbose, provider)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if opts.Verbosity != tt.expected {
				t.Errorf("expected verbosity %d, got %d", tt.expected, opts.Verbosity)
			}
		})
	}
}

func TestNewPreservesArguments(t *testing.T) {
	args := []string{"add", "foo", "bar"}
	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	opts, err := New("", "", args, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(opts.Arguments) != len(args) {
		t.Errorf("expected %d arguments, got %d", len(args), len(opts.Arguments))
	}
	for i, arg := range args {
		if opts.Arguments[i] != arg {
			t.Errorf("expected argument %d to be %s, got %s", i, arg, opts.Arguments[i])
		}
	}
}

func TestNewWithEmptyArguments(t *testing.T) {
	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	opts, err := New("", "", []string{}, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Arguments == nil {
		t.Error("expected empty slice, got nil")
	}
	if len(opts.Arguments) != 0 {
		t.Errorf("expected 0 arguments, got %d", len(opts.Arguments))
	}
}

func TestNewWithNilArguments(t *testing.T) {
	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	opts, err := New("", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Arguments != nil {
		t.Error("expected nil arguments to remain nil")
	}
}

func TestNewWithProviderStored(t *testing.T) {
	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	opts, err := New("", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.provider == nil {
		t.Error("expected provider to be stored in opts")
	}
}

func TestNewWithPathsContainingSpecialCharacters(t *testing.T) {
	provider := mockProvider{userConfigDir: "/home/user/.config"}
	tests := []struct {
		name     string
		pwd      string
		expected string
	}{
		{"spaces", "/path with spaces", "/path with spaces/projector/config.json"},
		{"unicode", "/用户/文档", "/用户/文档/projector/config.json"},
		{"dots", "/path/../other", "/path/../other/projector/config.json"},
		{"mixed", "/path-with_underscores.123", "/path-with_underscores.123/projector/config.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := New(tt.pwd, "", nil, false, false, provider)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if opts.Pwd != tt.pwd {
				t.Errorf("expected pwd %s, got %s", tt.pwd, opts.Pwd)
			}
		})
	}
}

func TestNewAllFieldsPopulated(t *testing.T) {
	provider := mockProvider{pwd: "/mock", userConfigDir: "/cfg"}
	opts, err := New(
		"/custom/pwd",
		"/custom/config.json",
		[]string{"cmd", "arg1"},
		true,
		false,
		provider,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.Pwd != "/custom/pwd" {
		t.Errorf("pwd mismatch: expected /custom/pwd, got %s", opts.Pwd)
	}
	if opts.ConfigPath != "/custom/config.json" {
		t.Errorf("config path mismatch: expected /custom/config.json, got %s", opts.ConfigPath)
	}
	if len(opts.Arguments) != 2 || opts.Arguments[0] != "cmd" || opts.Arguments[1] != "arg1" {
		t.Errorf("arguments mismatch: expected [cmd arg1], got %v", opts.Arguments)
	}
	if opts.Verbosity != 1 {
		t.Errorf("verbosity mismatch: expected 1, got %d", opts.Verbosity)
	}
}

func TestNewBothDefaultsWithProviderErrors(t *testing.T) {
	provider := mockProvider{
		pwdErr:        errors.New("pwd fail"),
		userConfigErr: errors.New("config fail"),
	}

	_, err := New("", "", nil, false, false, provider)
	if err == nil {
		t.Fatal("expected error")
	}

	if err.Error() != "failed to get pwd: pwd fail" {
		t.Errorf("should fail on pwd first, got: %v", err)
	}
}

func TestNewConfigErrorAfterPwdSuccess(t *testing.T) {
	provider := mockProvider{
		pwd:           "/success",
		userConfigErr: errors.New("config fail"),
	}

	_, err := New("", "", nil, false, false, provider)
	if err == nil {
		t.Fatal("expected error")
	}

	if err.Error() != "failed to get user config dir: config fail" {
		t.Errorf("expected config error, got: %v", err)
	}
}

func TestNewProviderNotCalledWhenValuesProvided(t *testing.T) {
	callCount := 0
	provider := &countingMockProvider{
		mockProvider: mockProvider{pwd: "/pwd", userConfigDir: "/config"},
		callCount:    &callCount,
	}

	_, err := New("/provided", "/provided/config.json", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if callCount != 0 {
		t.Errorf("expected provider methods not to be called when values provided, got %d calls", callCount)
	}
}

type countingMockProvider struct {
	mockProvider
	callCount *int
}

func (c *countingMockProvider) GetPwd() (string, error) {
	*c.callCount++
	return c.mockProvider.GetPwd()
}

func (c *countingMockProvider) GetUserConfigDir() (string, error) {
	*c.callCount++
	return c.mockProvider.GetUserConfigDir()
}

func TestNewWithLargeArgumentSlice(t *testing.T) {
	args := make([]string, 1000)
	for i := range args {
		args[i] = "arg"
	}
	provider := mockProvider{pwd: "/pwd", userConfigDir: "/config"}
	opts, err := New("", "", args, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(opts.Arguments) != 1000 {
		t.Errorf("expected 1000 arguments, got %d", len(opts.Arguments))
	}
}

func TestNewWithEmptyStringProviderValues(t *testing.T) {
	provider := mockProvider{pwd: "", userConfigDir: ""}
	opts, err := New("", "", nil, false, false, provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Pwd != "" {
		t.Errorf("expected empty pwd, got %s", opts.Pwd)
	}
	if opts.ConfigPath != "projector/config.json" {
		t.Errorf("expected projector/config.json with empty config dir, got %s", opts.ConfigPath)
	}
}

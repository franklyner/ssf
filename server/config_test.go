package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestCreateConfigFromFile(t *testing.T) {
	resetConfigTestState(t)
	dir := writeTestConfig(t, `{
		"port": "5050",
		"readTimeout": "2m",
		"name": "from-file"
	}`)

	cfg := CreateConfig(dir, "app", []string{"port", "readTimeout", "name"})

	if got := cfg.Get("port"); got != "5050" {
		t.Errorf("port = %q, want %q", got, "5050")
	}
	if got := cfg.Get("readTimeout"); got != "2m" {
		t.Errorf("readTimeout = %q, want %q", got, "2m")
	}
	if got := cfg.Get("name"); got != "from-file" {
		t.Errorf("name = %q, want %q", got, "from-file")
	}
}

func TestCreateConfigFromEnvWithoutFile(t *testing.T) {
	resetConfigTestState(t)
	t.Setenv("PORT", "6060")
	t.Setenv("READTIMEOUT", "3m")
	t.Setenv("NAME", "from-env")

	cfg := CreateConfig(t.TempDir(), "missing", []string{"port", "readTimeout", "name"})

	if got := cfg.Get("port"); got != "6060" {
		t.Errorf("port = %q, want %q", got, "6060")
	}
	if got := cfg.Get("readTimeout"); got != "3m" {
		t.Errorf("readTimeout = %q, want %q", got, "3m")
	}
	if got := cfg.Get("name"); got != "from-env" {
		t.Errorf("name = %q, want %q", got, "from-env")
	}
}

func TestCreateConfigEnvOverridesFile(t *testing.T) {
	resetConfigTestState(t)
	dir := writeTestConfig(t, `{
		"port": "5050",
		"readTimeout": "2m",
		"name": "from-file"
	}`)
	t.Setenv("PORT", "7070")
	t.Setenv("NAME", "from-env")

	cfg := CreateConfig(dir, "app", []string{"port", "readTimeout", "name"})

	if got := cfg.Get("port"); got != "7070" {
		t.Errorf("port = %q, want env override %q", got, "7070")
	}
	if got := cfg.Get("readTimeout"); got != "2m" {
		t.Errorf("readTimeout = %q, want file value %q", got, "2m")
	}
	if got := cfg.Get("name"); got != "from-env" {
		t.Errorf("name = %q, want env override %q", got, "from-env")
	}
}

func TestCreateConfigCamelCaseEnvName(t *testing.T) {
	resetConfigTestState(t)
	t.Setenv("READTIMEOUT", "4m")

	cfg := CreateConfig(t.TempDir(), "missing", []string{"readTimeout"})

	if got := cfg.Get("readTimeout"); got != "4m" {
		t.Errorf("readTimeout = %q, want %q from READTIMEOUT", got, "4m")
	}
}

func TestCreateConfigMissingRequiredPropertyPanics(t *testing.T) {
	resetConfigTestState(t)

	defer func() {
		if recover() == nil {
			t.Fatal("CreateConfig should panic when a required property is missing from file and environment")
		}
	}()

	CreateConfig(t.TempDir(), "missing", []string{"port"})
}

func resetConfigTestState(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)

	for _, key := range []string{"PORT", "READTIMEOUT", "NAME"} {
		t.Setenv(key, "")
	}
}

func writeTestConfig(t *testing.T, contents string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "app.json")
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	return dir
}

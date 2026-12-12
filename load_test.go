package appconfig_test

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ianflanagan1/appconfig"
	"github.com/ianflanagan1/tomlconfig"
)

type testConfig struct {
	Name string
}

func parseTestConfig(data tomlconfig.Data) (testConfig, error) {
	name, err := data.String("name")
	if err != nil {
		return testConfig{}, err
	}
	return testConfig{Name: name}, nil
}

// inTempDir makes a fresh temporary directory the working directory for the
// rest of the test, writes each file in files with the given name value, and
// restores the original working directory afterwards.
func inTempDir(t *testing.T, files map[string]string) string {
	t.Helper()

	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("change working directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	for relativePath, name := range files {
		writeConfig(t, filepath.Join(dir, relativePath), "name = \""+name+"\"\n")
	}
	return dir
}

func writeConfig(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

// parseFlags defines --config for name on a fresh FlagSet, parses arguments
// with it and returns the ConfigFlag and the parse error.
func parseFlags(t *testing.T, name string, arguments ...string) (*appconfig.ConfigFlag, error) {
	t.Helper()

	flagSet := flag.NewFlagSet("app", flag.ContinueOnError)
	flagSet.SetOutput(io.Discard)
	configFlag := appconfig.AddConfigFlag(flagSet, name)
	return configFlag, flagSet.Parse(arguments)
}

func mustParseFlags(t *testing.T, name string, arguments ...string) *appconfig.ConfigFlag {
	t.Helper()

	configFlag, err := parseFlags(t, name, arguments...)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return configFlag
}

func TestWithoutTheFlagTheRootLevelDefaultFileIsLoaded(t *testing.T) {
	inTempDir(t, map[string]string{"app.toml": "root"})

	got, err := appconfig.Load(mustParseFlags(t, "app"), parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "root" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "root")
	}
}

func TestWithoutTheFlagTheDotConfigDefaultFileIsLoaded(t *testing.T) {
	inTempDir(t, map[string]string{filepath.Join(".config", "app.toml"): "dot-config"})

	got, err := appconfig.Load(mustParseFlags(t, "app"), parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "dot-config" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "dot-config")
	}
}

func TestTheFlagsPathIsLoadedInsteadOfTheDefaultFiles(t *testing.T) {
	dir := inTempDir(t, map[string]string{
		"app.toml":                           "root",
		filepath.Join(".config", "app.toml"): "dot-config",
	})
	path := filepath.Join(dir, "custom", "location.toml")
	writeConfig(t, path, "name = \"custom\"\n")

	got, err := appconfig.Load(mustParseFlags(t, "app", "--config", path), parseTestConfig)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Name != "custom" {
		t.Fatalf("Load() name = %q, want %q", got.Name, "custom")
	}
}

func TestAnEmptyFlagIsRejectedWhenTheFlagsAreParsed(t *testing.T) {
	_, err := parseFlags(t, "app", "--config", "")
	if err == nil {
		t.Fatal("Parse() error = nil, want an error for an empty --config")
	}
}

func TestAFlagPathThatDoesNotExistIsAnErrorRatherThanFallingBackToTheDefaults(t *testing.T) {
	dir := inTempDir(t, map[string]string{"app.toml": "root"})
	path := filepath.Join(dir, "missing.toml")

	_, err := appconfig.Load(mustParseFlags(t, "app", "--config", path), parseTestConfig)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load() error = %v, want errors.Is(_, os.ErrNotExist)", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("Load() error = %q, want it to name %q", err, path)
	}
}

func TestDefaultDiscoveryFailures(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		configName string
		wantErr    error
	}{
		{
			name:       "neither default file existing is ErrNoFile",
			files:      map[string]string{},
			configName: "app",
			wantErr:    appconfig.ErrNoFile,
		},
		{
			name: "both default files existing is ErrMultipleFiles",
			files: map[string]string{
				"app.toml":                           "root",
				filepath.Join(".config", "app.toml"): "dot-config",
			},
			configName: "app",
			wantErr:    appconfig.ErrMultipleFiles,
		},
		{
			name:       "a name with a path separator is ErrInvalidName",
			files:      map[string]string{},
			configName: "../app",
			wantErr:    appconfig.ErrInvalidName,
		},
		{
			name:       "a name with a .toml extension is ErrInvalidName",
			files:      map[string]string{},
			configName: "app.toml",
			wantErr:    appconfig.ErrInvalidName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inTempDir(t, tt.files)

			_, err := appconfig.Load(mustParseFlags(t, tt.configName), parseTestConfig)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Load() error = %v, want errors.Is(_, %v)", err, tt.wantErr)
			}
		})
	}
}

func TestAnInvalidNameIsAnErrorEvenWhenTheFlagIsGiven(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "custom.toml")
	writeConfig(t, path, "name = \"custom\"\n")

	_, err := appconfig.Load(mustParseFlags(t, "app.toml", "--config", path), parseTestConfig)
	if !errors.Is(err, appconfig.ErrInvalidName) {
		t.Fatalf("Load() error = %v, want errors.Is(_, ErrInvalidName)", err)
	}
}

func TestAParseFailureIsReturnedWithTheFilePath(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "name = 42\n")

	_, err := appconfig.Load(mustParseFlags(t, "app", "--config", path), parseTestConfig)
	if !errors.Is(err, tomlconfig.ErrWrongType) {
		t.Fatalf("Load() error = %v, want errors.Is(_, ErrWrongType)", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("Load() error = %q, want it to name %q", err, path)
	}
}

func TestAnUnknownKeyIsReturnedWithTheFilePath(t *testing.T) {
	dir := inTempDir(t, nil)
	path := filepath.Join(dir, "app.toml")
	writeConfig(t, path, "name = \"app\"\nstale = 1\n")

	_, err := appconfig.Load(mustParseFlags(t, "app", "--config", path), parseTestConfig)
	if !errors.Is(err, tomlconfig.ErrUnknownKey) {
		t.Fatalf("Load() error = %v, want errors.Is(_, ErrUnknownKey)", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("Load() error = %q, want it to name %q", err, path)
	}
}

func TestTheFlagsUsageNamesTheDefaultFiles(t *testing.T) {
	flagSet := flag.NewFlagSet("app", flag.ContinueOnError)
	appconfig.AddConfigFlag(flagSet, "myapp")

	var usage strings.Builder
	flagSet.SetOutput(&usage)
	flagSet.PrintDefaults()

	for _, want := range []string{"-config path", "./myapp.toml", "./.config/myapp.toml"} {
		if !strings.Contains(usage.String(), want) {
			t.Fatalf("usage = %q, want it to contain %q", usage.String(), want)
		}
	}
}

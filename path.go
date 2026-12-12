package appconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrNoFile indicates that neither default config file was found.
	ErrNoFile = errors.New("no config file found")

	// ErrMultipleFiles indicates that both default config files exist.
	ErrMultipleFiles = errors.New("multiple config files found")

	// ErrInvalidName indicates that the name passed to AddConfigFlag can't be
	// used as the base name of a config file.
	ErrInvalidName = errors.New("invalid config name")
)

// checkName returns ErrInvalidName unless name is a single filename component
// without a .toml extension.
func checkName(name string) error {
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\`) || filepath.VolumeName(name) != "" ||
		strings.EqualFold(filepath.Ext(name), ".toml") {
		return fmt.Errorf("%w: %q must be a single filename component without an extension", ErrInvalidName, name)
	}
	return nil
}

// resolvePath chooses the config file to use: the --config path when one was
// given, otherwise the sole default file for its name. See Load for the rules.
func resolvePath(configFlag *ConfigFlag) (string, error) {
	if configFlag.path != nil {
		return *configFlag.path, nil
	}

	name := configFlag.name

	candidates := []string{
		name + ".toml",
		filepath.Join(".config", name+".toml"),
	}

	existing := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return "", fmt.Errorf("check config file %q: %w", candidate, err)
		}

		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("config path %q is not a regular file", candidate)
		}

		existing = append(existing, candidate)
	}

	switch len(existing) {
	case 0:
		return "", fmt.Errorf("%w for %q (checked %q and %q)", ErrNoFile, name, candidates[0], candidates[1])
	case 1:
		return existing[0], nil
	default:
		return "", fmt.Errorf("%w for %q: %q and %q", ErrMultipleFiles, name, existing[0], existing[1])
	}
}

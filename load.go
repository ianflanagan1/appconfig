// Package appconfig gives an application the usual way to find its TOML config
// file: a --config flag, or else one of two default files named after the
// application. It reads the file and parses it with package tomlconfig.
package appconfig

import (
	"fmt"
	"os"

	"github.com/ianflanagan1/tomlconfig"
)

// Load reads the application's TOML config file and returns what parse makes
// of it. Call it after parsing the FlagSet that configFlag came from.
//
// The name given to AddConfigFlag is the base name of the default files. It
// must be a single filename component without a .toml extension, or Load
// returns ErrInvalidName, whether or not --config was given.
//
// When --config was given, Load reads that file and skips the defaults: a
// file that can't be read is an error, not a fallback to the defaults.
//
// Otherwise Load looks relative to the process's current working directory for
// ./{name}.toml and ./.config/{name}.toml, and reads the one that exists. It
// returns ErrNoFile if neither exists and ErrMultipleFiles if both do.
//
// Every error that concerns a file names it.
func Load[T any](configFlag *ConfigFlag, parse tomlconfig.ParseFunc[T]) (T, error) {
	var zero T

	if err := checkName(configFlag.name); err != nil {
		return zero, err
	}

	path, err := resolvePath(configFlag)
	if err != nil {
		return zero, err
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		return zero, fmt.Errorf("read config file %q: %w", path, err)
	}

	result, err := tomlconfig.Parse(string(contents), parse)
	if err != nil {
		return zero, fmt.Errorf("config file %q: %w", path, err)
	}

	return result, nil
}

package appconfig

import (
	"errors"
	"flag"
	"fmt"
)

// ConfigFlag holds the base name of an application's default config files and
// the path given by the --config flag, if one was given. Get one from
// AddConfigFlag and pass it to Load after the FlagSet is parsed.
type ConfigFlag struct {
	name string
	path *string
}

// AddConfigFlag defines the --config flag on flagSet, with the same name and
// usage in every application. name is the base name of the default config
// files, usually the program's name: see Load.
func AddConfigFlag(flagSet *flag.FlagSet, name string) *ConfigFlag {
	configFlag := &ConfigFlag{name: name, path: nil}
	usage := fmt.Sprintf("`path` to the TOML config file (default: ./%s.toml or ./.config/%s.toml)", name, name)
	flagSet.Var(configFlag, "config", usage)
	return configFlag
}

// Set records the path the --config flag was given. It implements flag.Value,
// and rejects an empty path rather than taking it as a request for the
// default files.
func (f *ConfigFlag) Set(value string) error {
	if value == "" {
		return errors.New("must not be empty")
	}
	f.path = &value
	return nil
}

// String returns the path the --config flag was given, or "" if it wasn't
// given. It implements flag.Value.
func (f *ConfigFlag) String() string {
	if f == nil || f.path == nil {
		return ""
	}
	return *f.path
}

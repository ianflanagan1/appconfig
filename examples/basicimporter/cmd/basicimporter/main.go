// Command basicimporter shows appconfig in use: it loads its TOML config file,
// whose path the -config flag can give, and prints the values it read.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ianflanagan1/appconfig"
	"github.com/ianflanagan1/appconfig/examples/basicimporter/internal/config"
)

const programName = "basicimporter"

func run(arguments []string, stdout io.Writer) error {
	// Flags
	flagSet := flag.NewFlagSet(programName, flag.ContinueOnError)
	configFlag := appconfig.AddConfigFlag(flagSet, programName)

	if err := flagSet.Parse(arguments); err != nil {
		return err
	}
	if flagSet.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flagSet.Args())
	}

	// Config
	effectiveConfig, err := appconfig.Load(configFlag, config.Parse)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(
		stdout,
		"Loaded config: server=%s:%d log-level=%s\n",
		effectiveConfig.Server.Host,
		effectiveConfig.Server.Port,
		effectiveConfig.Log.Level,
	)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, programName+":", err)
		os.Exit(1)
	}
}

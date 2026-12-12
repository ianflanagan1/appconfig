# appconfig

Gives every application the same way to find, read and parse its TOML config
file: a `--config` flag, or else one of two default files named after the
program. Parsing is done by [tomlconfig](https://github.com/ianflanagan1/tomlconfig), whose
`tomlconfig.ParseFunc` the application supplies.

## Requirements

- Go 1.27 or later

## Install

```sh
go get github.com/ianflanagan1/appconfig
```

## Usage

Write the application's parser as a `tomlconfig.ParseFunc`: see tomlconfig's
README. Then, in `main`, define `--config` on the program's `FlagSet` with
`appconfig.AddConfigFlag` and the program's name, beside any flags of the
program's own, parse the flags, then call `appconfig.Load`:

```go
flagSet := flag.NewFlagSet("myapp", flag.ContinueOnError)
configFlag := appconfig.AddConfigFlag(flagSet, "myapp")
if err := flagSet.Parse(arguments); err != nil {
    return err
}

cfg, err := appconfig.Load(configFlag, config.Parse)
if err != nil {
    return err
}

// Pass cfg or its values into the application's runtime components.
```

## File discovery

When `--config` was given, `appconfig.Load` reads that file and skips default
discovery. A file that can't be read is an error, not a fallback to the
defaults, and `--config ""` is rejected when the flags are parsed.

When `--config` wasn't given, discovery is relative to the process's current
working directory and checks these two locations:

1. `./{name}.toml`
2. `./.config/{name}.toml`

Exactly one must exist. If neither exists, `Load` returns an error that matches
`appconfig.ErrNoFile`. If both exist, it returns an error that matches
`appconfig.ErrMultipleFiles`. Existing candidates must be regular
files; symbolic links to regular files are accepted.

The name given to `AddConfigFlag`, usually the program's name, must be a
single filename component,
without a path separator. Do not include the `.toml` extension. Otherwise
`Load` returns an error that matches `appconfig.ErrInvalidName`, whether or not
`--config` was given.

Decoding, unknown keys and the parser's errors are tomlconfig's: see its README.
Every error `Load` returns that concerns a file names the file.

## Example importer

The `examples/basicimporter` directory is a small importing CLI application.
Its parser is in `internal/config` and its entrypoint in
`cmd/basicimporter`. It defines its own config schema, exposes a `--config`
flag with `appconfig`, uses default file discovery when the flag is omitted,
loads the TOML once, and validates the result.

Run it from its own directory so the sample `basicimporter.toml` is in the
process's current working directory:

```sh
cd examples/basicimporter
go run ./cmd/basicimporter
```

Use an explicit file:

```sh
go run ./cmd/basicimporter --config ./path/to/another.toml
```

To exercise the `.config` default, move the sample file to
`.config/basicimporter.toml` (and remove the root-level copy first).

## Tests

From the module root:

```sh
devbox run -- task check
```

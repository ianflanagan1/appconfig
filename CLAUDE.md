# appconfig

`devbox run -- task check` runs every check: vet, golangci-lint (with exhaustruct,
which requires every field in every struct literal, and exhaustive, which requires
every constant of an enum in each switch on it), the custom analyzers and the
tests.

The tasks and linter settings come from go-preset-ianf-strict-2
(`~/projects/go/presets/ianf-strict-2`): each task in `Taskfile.yml` runs the
preset's task of the same name from its `Taskfile.project.yml`, and golangci-lint
reads the preset's `.config/.golangci.yml`. Change a check there, not here.

It imports github.com/ianflanagan1/tomlconfig, which isn't published yet, and
the preset's `analyze` task runs custom analyzers (in
`~/projects/go/custom-analyzers` and `~/projects/go/presets`), which aren't
either. Until they are,
`go.work` (not committed, a symlink to `../shared.go.work`, the workspace the Go projects in `~/projects/go` share) supplies them all from `../tomlconfig` and
the analyzers' directories, and `go.mod` has no `require` for tomlconfig, because a
`require` needs a published version. Once tomlconfig has a tagged release, run
`go get github.com/ianflanagan1/tomlconfig@<tag>`.

The preset's `analyze` task runs each analyzer with `go run` on `./...`.

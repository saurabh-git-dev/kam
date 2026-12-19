# Combined migrations (generated)

`go generate ./internal/database/migrations` fills this folder from `internal/core/migrations` and the `migrations/`
folder of every provider under `providers/`, after checking them (`internal/database/migration/rules`). kam embeds
it and runs the files in the order `manifest.json` gives: core first, then each provider. Everything here but this
file and `files.go` is gitignored, so never edit it: change the migrations where they come from.

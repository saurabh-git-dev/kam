// Package migrations holds every migration of kam, combined from internal/core/migrations and from the migrations
// folder of each provider, with manifest.json saying in which order they run. All but this file and README.md is
// written by go generate and gitignored: edit the migrations where they come from.
//
// go generate ./... combines them, then sqlc writes the Go code of every queries folder from them. That code is
// gitignored too, so a fresh checkout builds only after go generate ./...
package migrations

import "embed"

//go:generate go run ../migration/collect
//go:generate go run ../migration/sqlc

// Files are the combined migrations: core/NNNN_*.sql, <point>.<vendor>/NNNN_*.sql and manifest.json.
//
//go:embed *
var Files embed.FS

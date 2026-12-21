//go:build !js

// Command kam-wasm is a size experiment for a browser demo: only the HTTP handler over the database, no
// background jobs, backups, restore or CLI. Build it with GOOS=js GOARCH=wasm.
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		log.Fatal(err)
	}
	handler := core.Handler(app.App{DB: db, IntegrationCipher: secretKey(), Origin: os.Getenv("KAM_ORIGIN")})
	address := os.Getenv("KAM_ADDR")
	if address == "" {
		address = ":8080"
	}
	log.Fatal(http.ListenAndServe(address, handler))
}

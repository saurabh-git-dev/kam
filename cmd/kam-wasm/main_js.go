//go:build js

// The browser build: the API runs in a Web Worker over PGlite. JS hands Postgres wire bytes through
// globalThis.kamPg and calls globalThis.kamServe for each API request; there is no network and no port.
package main

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"syscall/js"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	config, err := pgxpool.ParseConfig("postgres://postgres@pglite/postgres?sslmode=disable&pool_max_conns=1")
	if err != nil {
		log.Fatal(err)
	}
	config.ConnConfig.LookupFunc = func(context.Context, string) ([]string, error) { return []string{"pglite"}, nil }
	config.ConnConfig.DialFunc = dialPGlite
	// PGlite has one session for the life of the page; prepared statements from a connection pgx dropped would clash
	// with the names of a new one, so each connection starts clean and then caches its statements.
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "DEALLOCATE ALL", pgx.QueryExecModeSimpleProtocol)
		return err
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		fail(err)
		return
	}
	// The page skips the migrations when its database was made by, or already brought up to, this build.
	if !js.Global().Get("kamSkipMigrations").Truthy() {
		if err := migration.Run(ctx, db, false); err != nil {
			fail(err)
			return
		}
	}
	handler := core.Handler(app.App{DB: db, IntegrationCipher: secretKey(), Origin: js.Global().Get("location").Get("origin").String()})
	js.Global().Set("kamServe", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return promise(func() (any, error) { return serve(handler, args), nil })
	}))
	js.Global().Call("kamReady")
	select {}
}

func fail(err error) {
	log.Print(err)
	js.Global().Call("kamFailed", err.Error())
}

// serve runs one request: args are method, URL, an array of [name, value] headers and a Uint8Array body or null.
func serve(handler http.Handler, args []js.Value) js.Value {
	var body []byte
	if b := args[3]; b.Truthy() {
		body = make([]byte, b.Get("length").Int())
		js.CopyBytesToGo(body, b)
	}
	request := httptest.NewRequest(args[0].String(), args[1].String(), bytes.NewReader(body))
	request.RemoteAddr = "127.0.0.1:1"
	for i, headers := 0, args[2]; i < headers.Length(); i++ {
		pair := headers.Index(i)
		request.Header.Add(pair.Index(0).String(), pair.Index(1).String())
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	headers := js.Global().Get("Array").New()
	for name, values := range recorder.Header() {
		for _, value := range values {
			headers.Call("push", js.ValueOf([]any{name, value}))
		}
	}
	out := js.Global().Get("Uint8Array").New(recorder.Body.Len())
	js.CopyBytesToJS(out, recorder.Body.Bytes())
	return js.ValueOf(map[string]any{"status": recorder.Code, "headers": headers, "body": out})
}

// promise runs work in a goroutine, since a JS call into Go must not block, and answers through a JS Promise.
func promise(work func() (any, error)) js.Value {
	return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve, reject := args[0], args[1]
		go func() {
			value, err := work()
			if err != nil {
				reject.Invoke(js.Global().Get("Error").New(err.Error()))
				return
			}
			resolve.Invoke(value)
		}()
		return nil
	}))
}

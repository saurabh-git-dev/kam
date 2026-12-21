package main

import (
	"kam/internal/core/app"
)

// demoKey is public, and the same in every copy of the demo: base64 of "kam demo, not a secret key 00000". The demo keeps
// its data in the visitor's own browser, so there is nothing to keep secret from anyone.
const demoKey = "a2FtIGRlbW8sIG5vdCBhIHNlY3JldCBrZXkgMDAwMDA="

func secretKey() *app.SecretKey {
	key, err := app.NewSecretKey(demoKey)
	if err != nil {
		panic(err)
	}
	return key
}

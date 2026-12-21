package app

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestKeysForOnePurpose(t *testing.T) {
	secret, err := NewSecretKey(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	if err != nil {
		t.Fatal(err)
	}
	one, err := secret.For("one")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := secret.For("one")
	other, _ := secret.For("other")
	sealed := one.Seal(nil, nil, []byte("hello"), nil)
	if plain, err := again.Open(nil, nil, sealed, nil); err != nil || string(plain) != "hello" {
		t.Errorf("the same purpose reads %q, %v", plain, err)
	}
	if _, err := other.Open(nil, nil, sealed, nil); err == nil {
		t.Error("another purpose reads it too")
	}
	if _, err := secret.Open(nil, nil, sealed, nil); err == nil {
		t.Error("the secret key itself reads it too")
	}
}

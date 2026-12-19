package notifications

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"math/big"
	"net/http"
	"strings"
	"testing"

	"kam/test/fakes"
)

func TestPushRecordRFC8291(t *testing.T) {
	decode := func(s string) []byte {
		b, e := Push64.DecodeString(s)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	sender, e := ecdh.P256().NewPrivateKey(decode("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if e != nil {
		t.Fatal(e)
	}
	receiver, e := ecdh.P256().NewPublicKey(decode("BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"))
	if e != nil {
		t.Fatal(e)
	}
	record, e := pushRecord(sender, receiver, decode("BTBZMqHH6r4Tts7J_aSIgg"), decode("DGv6ra1nlYgDCS1FRnbzlw"), []byte("When I grow up, I want to be a watermelon"))
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(record[86:], decode("8pfeW0KbunFT06SuDKoJH9Ql87S1QUrdirN6GcG7sFz1y1sqLgVi1VhjVkHsUoEsbI_0LpXMuGvnzQ")) {
		t.Fatalf("unexpected ciphertext %x", record)
	}
}

func TestSignedPush(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	peer, e := ecdh.P256().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	p := PushSubscription{Endpoint: "https://localhost/private"}
	p.Keys.P256dh = Push64.EncodeToString(peer.PublicKey().Bytes())
	p.Keys.Auth = Push64.EncodeToString(make([]byte, 16))
	if _, _, e := p.Validate(); e == nil {
		t.Fatal("accepted arbitrary endpoint")
	}
	p.Endpoint = "https://fcm.googleapis.com/test"
	client := &http.Client{Transport: fakes.PushTransport(func(req *http.Request) (*http.Response, error) {
		parts := strings.Split(strings.TrimPrefix(strings.Split(req.Header.Get("Authorization"), ",")[0], "vapid t="), ".")
		sig, e := Push64.DecodeString(parts[2])
		hash := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if e != nil || len(sig) != 64 || !ecdsa.Verify(&key.PublicKey, hash[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
			t.Fatal("invalid VAPID signature")
		}
		claims, _ := Push64.DecodeString(parts[1])
		if !bytes.Contains(claims, []byte(`"aud":"https://fcm.googleapis.com"`)) {
			t.Fatal("wrong VAPID audience")
		}
		b, e := io.ReadAll(req.Body)
		if e != nil || bytes.Contains(b, []byte("test body")) || len(b) != 112 || req.Header.Get("Content-Encoding") != "aes128gcm" {
			t.Fatal("invalid payload")
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})}
	status, e := sendPush(t.Context(), client, p, key, "admin@example.test", []byte("test body"))
	if e != nil || status != 201 {
		t.Fatal(status, e)
	}
}

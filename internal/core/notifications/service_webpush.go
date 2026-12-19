package notifications

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var Push64 = base64.RawURLEncoding

type PushSubscription struct {
	Endpoint string `json:"endpoint" check:"max=4096"`
	Keys     struct {
		P256dh string `json:"p256dh" check:"max=200"`
		Auth   string `json:"auth" check:"max=200"`
	} `json:"keys"`
}

func (p PushSubscription) Validate() (*ecdh.PublicKey, []byte, error) {
	u, err := url.Parse(p.Endpoint)
	invalid := errors.New("invalid push subscription")
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Host != u.Hostname() || len(p.Endpoint) > 4096 || len(u.Path) < 2 {
		return nil, nil, invalid
	}
	h := u.Host
	if h != "fcm.googleapis.com" && h != "updates.push.services.mozilla.com" && !strings.HasSuffix(h, ".push.apple.com") && !strings.HasSuffix(h, ".notify.windows.com") {
		return nil, nil, invalid
	}
	auth, err := Push64.DecodeString(p.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return nil, nil, invalid
	}
	raw, err := Push64.DecodeString(p.Keys.P256dh)
	if err != nil {
		return nil, nil, invalid
	}
	pub, err := ecdh.P256().NewPublicKey(raw)
	return pub, auth, err
}

// RFC 8291, single final record with an ephemeral P-256 sender key.
func pushRecord(sender *ecdh.PrivateKey, receiver *ecdh.PublicKey, auth, salt, body []byte) ([]byte, error) {
	if len(body) > 3993 || len(salt) != 16 {
		return nil, errors.New("invalid push record size")
	}
	shared, err := sender.ECDH(receiver)
	if err != nil {
		return nil, err
	}
	pub := sender.PublicKey().Bytes()
	ikm, err := hkdf.Key(sha256.New, shared, auth, "WebPush: info\x00"+string(receiver.Bytes())+string(pub), 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	record := binary.BigEndian.AppendUint32(bytes.Clone(salt), 4096)
	record = append(record, byte(len(pub)))
	record = append(record, pub...)
	return gcm.Seal(record, nonce, append(bytes.Clone(body), 2), nil), nil
}

func sendPush(ctx context.Context, client *http.Client, p PushSubscription, key *ecdsa.PrivateKey, contact string, body []byte) (int, error) {
	pub, auth, err := p.Validate()
	if err != nil {
		return 0, err
	}
	ephemeral, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return 0, err
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	data, err := pushRecord(ephemeral, pub, auth, salt, body)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.Endpoint, bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	claims, err := json.Marshal(map[string]any{"aud": "https://" + req.URL.Host, "exp": time.Now().Add(12 * time.Hour).Unix(), "sub": "mailto:" + contact})
	if err != nil {
		return 0, err
	}
	jwt := Push64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + Push64.EncodeToString(claims)
	hash := sha256.Sum256([]byte(jwt))
	r, s, err := ecdsa.Sign(rand.Reader, key, hash[:])
	if err != nil {
		return 0, err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	vapid, err := key.PublicKey.ECDH()
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "vapid t="+jwt+"."+Push64.EncodeToString(sig)+", k="+Push64.EncodeToString(vapid.Bytes()))
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", "120")
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	res.Body.Close()
	return res.StatusCode, nil
}

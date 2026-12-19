package github

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/go-jose/go-jose/v4"
)

func TestInstallationRepositoryNames(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	credentials := AppCredentials{ClientID: "example-app", PrivateKey: string(pem.EncodeToMemory(&pem.Block{
		Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))}
	client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		var body string
		status := http.StatusOK
		switch req.URL.Path {
		case "/app/installations/12/access_tokens":
			token := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
			if req.Method != http.MethodPost || !signedBy(token, key) {
				t.Fatal("installation token request must use the App JWT")
			}
			var request struct{ Permissions map[string]string }
			if json.NewDecoder(req.Body).Decode(&request) != nil || len(request.Permissions) != 1 || request.Permissions["metadata"] != "read" {
				t.Fatal("installation token must be scoped to metadata read access")
			}
			status = http.StatusCreated
			body = `{"token":"test-installation-token"}`
		case "/installation/repositories":
			if req.Method != http.MethodGet || req.Header.Get("Authorization") != "Bearer test-installation-token" {
				t.Fatal("listing request must use the installation token")
			}
			body = `{"total_count":4,"repositories":[
				{"id":1,"full_name":"example/public","visibility":"public","private":false},
				{"id":2,"full_name":"example/private","visibility":"private","private":true},
				{"id":3,"full_name":"example/internal","visibility":"internal","private":false},
				{"id":4,"description":"invalid fixture"}
			]}`
		default:
			t.Fatalf("unexpected GitHub request: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	rows, err := listInstallationRepositories(t.Context(), dotCom, client, credentials, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].FullName != "example/public" || rows[1].FullName != "example/private" || rows[2].FullName != "example/internal" {
		t.Fatalf("expected all three installed repository names, received %#v", rows)
	}
}

// signedBy reports whether a token is an RS256 JWS signed with the key.
func signedBy(token string, key *rsa.PrivateKey) bool {
	signed, err := jose.ParseSigned(token, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		return false
	}
	_, err = signed.Verify(&key.PublicKey)
	return err == nil
}

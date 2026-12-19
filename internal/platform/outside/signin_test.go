package outside

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// A service that cannot register kam reads kam's description, but only when kam has a public address for it.
func TestDocument(t *testing.T) {
	reads := true
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()
	answer := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+server.URL+`/.well-known/oauth-protected-resource/mcp"`)
		w.WriteHeader(401)
	})
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(w http.ResponseWriter, r *http.Request) {
		answer(w, map[string]any{"resource": server.URL + "/mcp", "authorization_servers": []string{server.URL}})
	})
	mux.HandleFunc("/.well-known/oauth-authorization-server", func(w http.ResponseWriter, r *http.Request) {
		answer(w, map[string]any{"issuer": server.URL, "authorization_endpoint": server.URL + "/login", "token_endpoint": server.URL + "/token",
			"response_types_supported": []string{"code"}, "code_challenge_methods_supported": []string{"S256"}, "client_id_metadata_document_supported": reads})
	})
	const document = "https://kam.example.test/api/pilot/client.json"
	begin := func(way Way) (string, error) {
		address, _, err := Begin(t.Context(), server.URL+"/mcp", way, "https://kam.example.test/back", "state")
		if err != nil {
			return "", err
		}
		u, _ := url.Parse(address)
		return u.Query().Get("client_id"), nil
	}
	if id, err := begin(Way{Document: document}); err != nil || id != document {
		t.Fatal(id, err)
	}
	if id, err := begin(Way{Document: document, App: App{ID: "typed"}}); err != nil || id != "typed" {
		t.Fatal("an app that an admin typed in comes first", id, err)
	}
	if id, err := begin(Way{}); err == nil {
		t.Fatal("without a public address there is nothing to read", id)
	}
	reads = false
	if id, err := begin(Way{Document: document}); err == nil {
		t.Fatal("this service does not read it", id)
	}
}

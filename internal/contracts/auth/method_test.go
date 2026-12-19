package auth

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestRoles(t *testing.T) {
	var claims map[string]any
	if err := json.Unmarshal([]byte(`{"realm_access":{"roles":["lead","dev"]},"resource_access":{"my.app":{"roles":["one"]}},"role":"single","groups":["a",5,"b"],"https://x.example/roles":["web"]}`), &claims); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"realm_access.roles":             {"lead", "dev"},
		"$.realm_access.roles":           {"lead", "dev"},
		`resource_access."my.app".roles`: {"one"},
		`"https://x.example/roles"`:      {"web"},
		"role":                           {"single"},
		"groups":                         {"a", "b"},
		"realm_access":                   nil,
		"role.deeper":                    nil,
		"missing.roles":                  nil,
		"":                               nil,
	} {
		parts, err := RolesPath(path)
		if got := RolesAt(claims, parts); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: got %v %v, want %v", path, got, err, want)
		}
	}
	for _, path := range []string{"a..b", ".a", "a.", `"a`, `"a"b`, `""`} {
		if CheckRolesPath(path) == nil {
			t.Errorf("%s should be refused", path)
		}
	}
}

func TestIssuer(t *testing.T) {
	for address, ok := range map[string]bool{
		"https://login.example.test/realms/main": true, "http://localhost:8080/realms/main": true, "http://127.0.0.1:5556/dex": true,
		"http://login.example.test": false, "https://u:p@login.example.test": false, "ftp://login.example.test": false, "login.example.test": false, "https://a.test/?x=1": false,
	} {
		if (Issuer(address) == nil) != ok {
			t.Errorf("%s: want %v", address, ok)
		}
	}
}

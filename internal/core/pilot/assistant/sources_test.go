package assistant

import (
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	for text, gone := range map[string]string{
		"a\nPASSWORD: longvalue\nb":                                                            "longvalue",
		"a\nexport AWS_SECRET_ACCESS_KEY=abcDEF/ghi\nb":                                        "abcDEF",
		"a\n+  \"client_secret\": \"two words\",\nb":                                           "two words",
		"a\n-const token = 'abcdef'\nb":                                                        "abcdef",
		"a\npostgres://kam:pw1234@db/kam\nb":                                                   "pw1234",
		"a\n" + "ghp_" + strings.Repeat("x", 30) + "\nb":                                       "xxx",
		"a\n-----BEGIN RSA PRIVATE KEY-----\nMIIabc\nMIIdef\n-----END RSA PRIVATE KEY-----\nb": "MII",
		"a\n+" + strings.Repeat("Ab1/", 16) + "\nb":                                            "Ab1/",
	} {
		if got := redact(text); strings.Contains(got, gone) || !strings.HasPrefix(got, "a\n") || !strings.HasSuffix(got, "\nb") {
			t.Errorf("%q became %q", text, got)
		}
	}
	for _, text := range []string{"token := next(ctx)", "The password field is empty", "if token == nil {", "tokens: 40"} {
		if got := redact(text); got != text {
			t.Errorf("%q became %q", text, got)
		}
	}
	for name, want := range map[string]bool{".env": true, "deploy/.env.production": true, "prod.env": true, "server.pem": true, ".env.example": false, "environment.md": false, "key.go": false} {
		if holdsKeys(name) != want {
			t.Errorf("%s: want %v", name, want)
		}
	}
}

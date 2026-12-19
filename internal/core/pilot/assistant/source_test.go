package assistant

import (
	"strings"
	"testing"
)

func TestRedactSource(t *testing.T) {
	for _, test := range [][3]string{
		{"pay.go", `const apiKey = "abcd1234efgh"`, "abcd1234"},
		{"pay.ts", `const x = { password: 'hunter2hunter2' }`, "hunter2"},
		{"pay.go", "// ghp_" + strings.Repeat("x", 30), "xxx"},
		{"pay.py", `URL = "postgres://kam:pw1234@db/kam"`, "pw1234"},
		{"config/app.yml", "db_password: correcthorse", "correcthorse"},
		{"k.go", "`-----BEGIN RSA PRIVATE KEY-----\nMIIabc\nMIIdef\n-----END RSA PRIVATE KEY-----`", "MII"},
	} {
		// Lines before and after stay where they are, because answers point to them.
		got := redactSource(test[0], "first\n"+test[1]+"\nlast")
		if strings.Contains(got, test[2]) || strings.Count(got, "\n") != strings.Count(test[1], "\n")+2 || !strings.HasPrefix(got, "first\n") || !strings.HasSuffix(got, "\nlast") {
			t.Errorf("%q became %q", test[1], got)
		}
	}
	// Code that only talks about passwords stays readable.
	for _, text := range []string{"func Login(password string, token string) error {", "token := next(ctx)", "if user.password == nil {", "password: string;", "secret = await load(name)"} {
		if got := redactSource("login.ts", text); got != text {
			t.Errorf("%q became %q", text, got)
		}
	}
	for name, left := range map[string]bool{"deploy/.env": true, "web/node_modules/a/b.js": true, "go.sum": true, "app.min.js": true, "src/pay.go": false, "distance/pay.go": false} {
		if (NotKept(name) != "") != left {
			t.Errorf("%s: %q", name, NotKept(name))
		}
	}
}

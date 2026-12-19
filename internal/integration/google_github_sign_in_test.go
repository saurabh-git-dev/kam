package integration

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"kam/internal/contracts/auth"
	googlesignin "kam/internal/signin/google"
	"kam/test/fakes"
)

type object = map[string]any

func testGoogleAndGitHub(t *testing.T, owner *browser, open func() *browser, google *testProvider, role func(string) string, text func(string, ...any) string) {
	const providers = "/api/settings/providers"
	hub := map[string]string{}
	var asked []string
	google.issuer = googlesignin.Issuer
	auth.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		res := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Request: req}
		path := req.URL.Host + req.URL.Path
		switch {
		case path == "github.com/login/oauth/access_token":
			raw, _ := io.ReadAll(req.Body)
			form, _ := url.ParseQuery(string(raw))
			body := `{"access_token":"hub token","token_type":"bearer"}`
			if form.Get("client_secret") != "hub secret" {
				body = `{"error":"incorrect_client_credentials"}`
			} else if form.Get("code") != "x" || form.Get("code_verifier") == "" {
				body = `{"error":"bad_verification_code"}`
			}
			res.Body = io.NopCloser(strings.NewReader(body))
		case req.URL.Host == "api.github.com":
			asked = append(asked, req.URL.Path)
			if req.Header.Get("Authorization") != "Bearer hub token" || hub[req.URL.Path] == "" {
				res.StatusCode = 403
			}
			res.Body = io.NopCloser(strings.NewReader(hub[req.URL.Path]))
		case req.URL.Host == "accounts.google.com":
			to := req.Clone(req.Context())
			to.URL, _ = url.Parse(google.URL + req.URL.Path)
			to.Host = ""
			return http.DefaultTransport.RoundTrip(to)
		default:
			return http.DefaultTransport.RoundTrip(req)
		}
		return res, nil
	})
	defer func() { auth.Transport, google.issuer = nil, "" }()
	// Each kind has its own addresses, and a provider is not found at those of another kind.
	signIn := func(kind, provider string, before func(to *url.URL)) string {
		t.Helper()
		b := open()
		if got := b.send("GET", "/api/auth/oidc/start/"+provider, nil).Header().Get("Location"); got != "/login?error=provider" {
			t.Fatal("started at the address of another kind:", got)
		}
		to, err := url.Parse(b.send("GET", "/api/auth/"+kind+"/start/"+provider, nil).Header().Get("Location"))
		if err != nil || to.Query().Get("code_challenge_method") != "S256" || !strings.HasSuffix(to.Query().Get("redirect_uri"), "/api/auth/"+kind+"/callback") {
			t.Fatal(to, err)
		}
		before(to)
		return b.send("GET", "/api/auth/"+kind+"/callback?code=x&state="+url.QueryEscape(to.Query().Get("state")), nil).Header().Get("Location")
	}
	want := func(got, want string) {
		t.Helper()
		if got != want {
			t.Fatalf("ended at %s, want %s", got, want)
		}
	}

	// Google has its address already. Without a domain, nobody new gets in.
	settings := object{"kind": "google", "name": "Google", "clientId": "kam", "secret": "google secret", "enabled": true, "createPeople": true, "roles": []object{{"value": "", "role": "member"}}}
	// A role for everyone without a domain only gets a warning in the form. Google and GitHub do not sync roles by themselves.
	added := field(t, owner.call(201, "POST", providers, settings), "id")
	if got := owner.call(200, "GET", providers, nil); !strings.Contains(got, `"syncRoles":false`) {
		t.Fatal(got)
	}
	owner.call(204, "POST", providers+"/"+added+"/remove", nil)
	settings["onlyFrom"] = "not a domain"
	owner.call(422, "POST", providers, settings)
	settings["onlyFrom"] = "Example.Test"
	id := field(t, owner.call(201, "POST", providers, settings), "id")
	owner.call(204, "POST", providers+"/"+id+"/test", nil)
	if got := open().call(200, "GET", "/api/auth/options", nil); !strings.Contains(got, `"kind":"google"`) {
		t.Fatal(got)
	}
	person := func(subject, email, domain string) string {
		t.Helper()
		return signIn("google", id, func(to *url.URL) {
			if len(strings.Fields(settings["onlyFrom"].(string))) == 1 && to.Query().Get("hd") != "example.test" {
				t.Fatal("Google is not asked for the domain", to)
			}
			google.nonce = to.Query().Get("nonce")
			google.claims = object{"sub": subject, "email": email, "email_verified": true, "name": "G " + subject}
			if domain != "" {
				google.claims["hd"] = domain
			}
		})
	}
	want(person("g1", "gina@example.test", "example.test"), "/")
	want(role("gina@example.test"), "member")
	// The address alone does not say that someone is from there.
	want(person("g2", "gus@example.test", ""), "/login?error=from")
	want(person("g3", "gus@other.test", "other.test"), "/login?error=from")
	want(text("SELECT count(*)::text FROM people WHERE email LIKE 'gus@%'"), "0")
	// Joining by email needs an address that Google answers for.
	settings["createPeople"], settings["onlyFrom"] = false, ""
	owner.call(200, "POST", providers+"/"+id, settings)
	want(person("g4", "harper@example.test", ""), "/login?error=account")
	want(person("g4", "harper@example.test", "example.test"), "/link-account")
	want(text("SELECT count(*)::text FROM oidc_identities WHERE subject='g4'"), "0")
	// What it is cannot change.
	settings["kind"] = "oidc"
	owner.call(200, "POST", providers+"/"+id, settings)
	want(text("SELECT kind||' '||issuer FROM sign_in_providers WHERE id=$1", id), "google https://accounts.google.com")

	// GitHub knows organizations and teams.
	settings = object{"kind": "github", "name": "GitHub", "clientId": "hub", "secret": "wrong", "enabled": true, "createPeople": true, "roles": []object{{"value": "", "role": "viewer"}}}
	owner.call(204, "POST", providers+"/"+field(t, owner.call(201, "POST", providers, settings), "id")+"/remove", nil)
	settings["roles"] = []object{{"value": "acme", "role": "member"}}
	owner.call(204, "POST", providers+"/"+field(t, owner.call(201, "POST", providers, settings), "id")+"/remove", nil)
	settings["onlyFrom"], settings["roles"] = "Acme", []object{{"value": "Acme/Leads", "role": "admin"}, {"value": "acme", "role": "member"}}
	id = field(t, owner.call(201, "POST", providers, settings), "id")
	if got := owner.call(502, "POST", providers+"/"+id+"/test", nil); !strings.Contains(got, "does not accept") {
		t.Fatal(got)
	}
	settings["secret"] = "hub secret"
	owner.call(200, "POST", providers+"/"+id, settings)
	owner.call(204, "POST", providers+"/"+id+"/test", nil)
	coder := func(number int, login, email string, verified bool, org, team string) string {
		t.Helper()
		hub["/user"] = fmt.Sprintf(`{"id":%d,"login":%q,"name":null}`, number, login)
		hub["/user/emails"] = fmt.Sprintf(`[{"email":"old@example.test","primary":false,"verified":true},{"email":%q,"primary":true,"verified":%t}]`, email, verified)
		hub["/user/memberships/orgs"], hub["/user/teams"] = `[]`, `[]`
		if org != "" {
			hub["/user/memberships/orgs"] = fmt.Sprintf(`[{"state":"active","organization":{"login":%q}},{"state":"pending","organization":{"login":"waiting"}}]`, org)
		}
		if team != "" {
			hub["/user/teams"] = fmt.Sprintf(`[{"slug":%q,"organization":{"login":%q}}]`, team, org)
		}
		return signIn("github", id, func(to *url.URL) {
			if to.Host != "github.com" || to.Query().Get("scope") != "read:user user:email read:org" {
				t.Fatal(to)
			}
		})
	}
	want(coder(1, "hana", "Hana@Example.test", true, "Acme", "leads"), "/")
	want(role("hana@example.test"), "admin")
	// The number counts and not the name, which someone else can take.
	want(coder(1, "hana-new", "other@example.test", true, "acme", ""), "/")
	// GitHub does not sync roles unless switched on, so the first role stays.
	want(role("hana@example.test"), "admin")
	// The login shows which GitHub account is linked, and follows a new name.
	want(text("SELECT account FROM oidc_identities i JOIN people p ON p.id=i.person_id WHERE p.email='hana@example.test' AND i.issuer='https://github.com'"), "hana-new")
	want(text("SELECT count(*)::text FROM people WHERE email='other@example.test'"), "0")
	want(coder(2, "hana", "two@example.test", false, "acme", ""), "/login?error=email")
	want(coder(3, "ivo", "ivo@example.test", true, "elsewhere", ""), "/login?error=from")
	want(coder(4, "ivo", "ivo@example.test", true, "", ""), "/login?error=from")
	// Without organizations, GitHub is not asked about them.
	settings["onlyFrom"], settings["roles"], settings["createPeople"] = "", []object{}, false
	owner.call(200, "POST", providers+"/"+id, settings)
	asked = nil
	want(signIn("github", id, func(to *url.URL) { want(to.Query().Get("scope"), "read:user user:email") }), "/login?error=account")
	want(strings.Join(asked, " "), "/user /user/emails")
	// Existing accounts are not taken over by an address: that account signs in first.
	hub["/user"] = `{"id":9,"login":"casey"}`
	hub["/user/emails"] = `[{"email":"casey@example.test","primary":true,"verified":true}]`
	want(signIn("github", id, func(*url.URL) {}), "/link-account")
	want(text("SELECT count(*)::text FROM oidc_identities WHERE subject='9' AND issuer=(SELECT issuer FROM sign_in_providers WHERE id=$1)", id), "0")
	if got := text("SELECT string_agg(encode(sealed_secret,'escape'),' ') FROM sign_in_providers"); strings.Contains(got, "hub secret") {
		t.Fatal("a secret is readable in the database")
	}
	for one := range strings.FieldsSeq(text("SELECT string_agg(id::text,' ') FROM sign_in_providers")) {
		owner.call(204, "POST", providers+"/"+one+"/remove", nil)
	}
}

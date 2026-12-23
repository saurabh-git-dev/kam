package github

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"

	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

const registrationPath = "/api/v1/integrations/github/registration"

// registrationForm is what GitHub needs to make the App. The browser carries it to the page below, sealed for the
// admin who started, so nobody can make kam send another form or send it elsewhere.
type registrationForm struct {
	Action   string `json:"action"`
	Manifest string `json:"manifest"`
}

func registrationScope(seal, person string) []byte {
	return []byte("github-registration:" + seal + ":" + person)
}

func (h handlers) registrationPage(person, action string, manifest gin.H) (string, error) {
	text, err := json.Marshal(manifest)
	if err != nil {
		return "", err
	}
	form, err := json.Marshal(registrationForm{Action: action, Manifest: string(text)})
	if err != nil {
		return "", err
	}
	sealed := h.plug.Secrets.Seal(form, registrationScope(h.plug.SealScope, person))
	return registrationPath + "/form?form=" + base64.RawURLEncoding.EncodeToString(sealed), nil
}

// ShowGitHubRegistration sends the browser on to GitHub with the App's manifest, which GitHub takes only as a posted
// form. kam's other pages may not post to another site, so this page has a policy of its own that allows this GitHub.
func (h handlers) ShowGitHubRegistration(c *gin.Context) {
	var form registrationForm
	sealed, err := base64.RawURLEncoding.DecodeString(c.Query("form"))
	if err == nil {
		sealed, err = h.plug.Secrets.Open(sealed, registrationScope(h.plug.SealScope, h.web.Me(c).ID.String()))
	}
	if err == nil {
		err = json.Unmarshal(sealed, &form)
	}
	action, wrong := url.Parse(form.Action)
	if err != nil || wrong != nil || action.Scheme != "https" || action.Host == "" {
		c.Redirect(http.StatusSeeOther, settingsPage+"?githubSetup=invalid_callback")
		return
	}
	c.Writer.Header().Del("Content-Security-Policy-Report-Only")
	c.Header("Content-Security-Policy", "default-src 'none'; script-src '"+submitHash+"'; form-action https://"+action.Host+
		"; base-uri 'none'; frame-ancestors 'none'")
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	_ = registrationTemplate.Execute(c.Writer, form)
}

const submitScript = `document.forms[0].submit()`

var submitHash = func() string {
	sum := sha256.Sum256([]byte(submitScript))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}()

var registrationTemplate = template.Must(template.New("registration").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark"><title>Create GitHub App · ` + product.Name + `</title></head><body>
<form method="post" action="{{.Action}}"><input type="hidden" name="manifest" value="{{.Manifest}}">
<button>Continue to GitHub</button></form>
<script>` + submitScript + `</script>
</body></html>
`))

type ShowGitHubRegistrationQuery struct {
	Form string `json:"form,omitempty" doc:"From the answer that started the registration."`
}

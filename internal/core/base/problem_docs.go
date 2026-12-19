package base

import (
	"encoding/json"
	"html/template"
	"strings"

	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

// ProblemPage serves the page each problem type points to, and a list of them all. Anyone may read them: they are
// for people who write programs against the API. Examples use this kam's own address.
func ProblemPage(c *gin.Context) {
	slug := strings.Trim(c.Param("slug"), "/")
	page := problemPage{Kinds: Kinds, Docs: strings.TrimSuffix(problemType(c, Kind{}), "/")}
	if slug != "" {
		for _, k := range Kinds {
			if k.Slug == slug {
				kind := k
				page.Kind = &kind
			}
		}
		if page.Kind == nil {
			Problem(c, NotFound, "There is no problem type with that name.")
			return
		}
		example := gin.H{"type": problemType(c, *page.Kind), "title": page.Kind.Title, "status": page.Kind.Status,
			"detail": page.Kind.Detail, "instance": "/api/v1/…", "code": page.Kind.Code, "requestId": "…"}
		if *page.Kind == Invalid {
			example["errors"] = []FieldError{{Pointer: "#/title", Detail: "Give it a title."}}
		}
		text, _ := json.MarshalIndent(example, "", "  ")
		page.Example = string(text)
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(200)
	_ = problemTemplate.Execute(c.Writer, page)
}

type problemPage struct {
	Kinds   []Kind
	Kind    *Kind
	Docs    string
	Example string
}

var problemTemplate = template.Must(template.New("problems").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{if .Kind}}{{.Kind.Title}} · {{end}}` + product.Name + ` API problems</title>
<link rel="icon" href="/favicon.ico" sizes="16x16 32x32 48x48"><link rel="icon" href="/icon-192.png" type="image/png" sizes="192x192">
<style>
:root{color-scheme:light dark;font:16px/1.5 system-ui,sans-serif}
body{max-width:44rem;margin:2rem auto;padding:0 1rem}
code,pre{font:14px/1.4 ui-monospace,monospace}pre{padding:1rem;border:1px solid #8884;border-radius:.5rem;overflow:auto}
table{border-collapse:collapse;width:100%}td,th{text-align:left;padding:.35rem .5rem;border-bottom:1px solid #8884}
a{color:inherit}
header{display:flex;align-items:center;gap:.5rem;font-weight:600}
</style></head><body>
<header><img src="/icon-192.png" width="28" height="28" alt="">` + product.Name + ` API</header>
{{if .Kind}}
<p><a href="{{.Docs}}">All problem types</a></p>
<h1>{{.Kind.Title}}</h1>
<p>Status <strong>{{.Kind.Status}}</strong>, code <code>{{.Kind.Code}}</code></p>
<p>{{.Kind.About}}</p>
<h2>Example</h2>
<pre>{{.Example}}</pre>
{{else}}
<h1>` + product.Name + ` API problems</h1>
<p>Every error of the ` + product.Name + ` API answers with <code>application/problem+json</code> (RFC 9457). <code>type</code> links to one
of the pages below, <code>code</code> stays the same for programs to rely on, and <code>detail</code> is the sentence to show
to people. <code>requestId</code> is also in the <code>X-Request-Id</code> header and in the server log, so an admin can find
what happened.</p>
<table><tr><th>Status</th><th>Code</th><th>Problem</th></tr>
{{range .Kinds}}<tr><td>{{.Status}}</td><td><code>{{.Code}}</code></td><td><a href="{{$.Docs}}/{{.Slug}}">{{.Title}}</a></td></tr>
{{end}}</table>
{{end}}
</body></html>
`))

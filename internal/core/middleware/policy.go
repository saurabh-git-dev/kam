package middleware

import (
	"strings"

	"kam/internal/core/app"
)

type contentPolicy struct{ header, value string }

// newContentPolicy says what a page of kam may load and run. If harmful content gets past kam's own cleaning, the
// browser still refuses to run it or to load anything from another site.
func newContentPolicy(a *app.App) contentPolicy {
	storage := ""
	if a.Attachments != nil {
		storage = " " + a.Attachments.Origin()
	}
	policy := contentPolicy{header: "Content-Security-Policy", value: strings.Join([]string{
		"default-src 'self'",
		"script-src 'self'",
		// React's style attributes, Mermaid and KaTeX all write inline styles.
		"style-src 'self' 'unsafe-inline'",
		// Diagrams and cleaned SVG files are data: pictures, and a file about to be uploaded is a blob: one.
		"img-src 'self' data: blob:" + storage,
		"media-src 'self' blob:" + storage,
		"frame-src 'self' blob:" + storage,
		"connect-src 'self'" + storage,
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'self'",
	}, "; ")}
	if a.PolicyReportOnly {
		policy.header += "-Report-Only"
	}
	return policy
}

package middleware

import (
	"strings"

	"kam/internal/core/app"
)

type contentPolicy struct{ header, value string }

// newContentPolicy says what a page of kam may load and run. If harmful content gets past kam's own cleaning, the
// browser still refuses to run it or to load anything from another site.
// Forms are not limited yet (form-action): the one that creates the GitHub App goes to an address that an admin types in
// that same step, so kam cannot allow it beforehand.
func newContentPolicy(a *app.App) contentPolicy {
	policy := contentPolicy{header: "Content-Security-Policy", value: strings.Join([]string{
		"default-src 'self'",
		"script-src 'self'",
		// React's style attributes, Mermaid and KaTeX all write inline styles.
		"style-src 'self' 'unsafe-inline'",
		// Diagrams and cleaned SVG files are data: pictures, and a file about to be uploaded is a blob: one.
		"img-src 'self' data: blob:",
		"media-src 'self' blob:",
		"frame-src 'self' blob:",
		// The previews of SVG and PDF files read a file about to be uploaded from its blob: address.
		"connect-src 'self' blob:",
		"object-src 'none'",
		"base-uri 'self'",
		"frame-ancestors 'self'",
	}, "; ")}
	if a.PolicyReportOnly {
		policy.header += "-Report-Only"
	}
	return policy
}

package oauth

import "strings"

// typographic are the characters kam's texts use that have a plain ASCII spelling.
var typographic = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, "–", "-", "—", "-", "…", "...", "\u00a0", " ")

// Described is a text as an OAuth error_description may hold it: RFC 6749 §5.2 allows the printable ASCII characters
// other than " and \ (%x20-21 / %x23-5B / %x5D-7E). Typographic characters get their plain spelling, and anything
// else outside that set is left out.
func Described(text string) string {
	text = typographic.Replace(text)
	var out strings.Builder
	for _, r := range text {
		if r == '"' {
			out.WriteByte('\'')
		} else if r >= 0x20 && r <= 0x7e && r != '\\' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

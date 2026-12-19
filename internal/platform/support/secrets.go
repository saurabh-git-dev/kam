package support

import (
	"regexp"
)

var secretInText = regexp.MustCompile(`(?i)\b(?:gh[pousr]_[a-z0-9]{20,}|github_pat_[a-z0-9_]{20,}|xox[a-z]-[a-z0-9-]{10,}|sk-[a-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|eyJ[a-z0-9_-]{10,}\.[a-z0-9_-]{10,}\.[a-z0-9_-]+)`)

var credentialURLInText = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)[^\s/:@]*:[^\s/@]+@`)

var assignmentInText = regexp.MustCompile(`(?i)\b(password|passwd|secret|token|api[_-]?key)(\s*[=:]\s*)[^\s"'` + "`" + `]{8,}`)

func ScrubSecrets(text string) string {
	text = secretInText.ReplaceAllString(text, "[secret removed]")
	text = credentialURLInText.ReplaceAllString(text, "${1}[secret removed]@")
	return assignmentInText.ReplaceAllString(text, "${1}${2}[secret removed]")
}

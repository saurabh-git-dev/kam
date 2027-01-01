package support

import (
	"errors"
	"io"
	"regexp"
	"strings"
)

var secretInText = regexp.MustCompile(`(?i)\b(?:gh[pousr]_[a-z0-9]{20,}|github_pat_[a-z0-9_]{20,}|xox[a-z]-[a-z0-9-]{10,}|sk-[a-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|eyJ[a-z0-9_-]{10,}\.[a-z0-9_-]{10,}\.[a-z0-9_-]+)`)

var credentialURLInText = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)[^\s/:@]*:[^\s/@]+@`)

var assignmentInText = regexp.MustCompile(`(?i)\b(password|passwd|secret|token|api[_-]?key)(\s*[=:]\s*)[^\s"'` + "`" + `]{8,}`)

// credential is anything that looks like a password or key, which a chat message or Pilot's sources never repeat.
var credential = regexp.MustCompile(`(?i)xox[abeprs]-[\w-]{10,}|xapp-[\w-]{10,}|gh[pousr]_\w{20,}|github_pat_\w{20,}|AKIA[0-9A-Z]{16}|sk-[\w-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY|eyJ[\w-]{10,}\.[\w-]{10,}\.[\w-]{10,}|https?://[^\s/:@]+:[^\s/@]+@|\b(?:password|passwd|secret|api[ _-]?key|token)\s*(?:is|[:=])\s*\S*[0-9]\S*`)

const SecretLeftOut = "[Left out: this looked like it contained a password or key]"

// LeaveOutSecrets replaces a text that looks like it contains a credential. The rest of it could be one too.
func LeaveOutSecrets(text string) string {
	if credential.MatchString(text) {
		return SecretLeftOut
	}
	return text
}

func ScrubSecrets(text string) string {
	text = secretInText.ReplaceAllString(text, "[secret removed]")
	text = credentialURLInText.ReplaceAllString(text, "${1}[secret removed]@")
	return assignmentInText.ReplaceAllString(text, "${1}${2}[secret removed]")
}

// HoldsSecret says whether a text looks like it contains a credential. It reads the text in overlapping parts, so a secret across two parts is still found.
func HoldsSecret(text io.Reader) (bool, error) {
	const part, overlap = 1 << 20, 4 << 10
	buffer, kept := make([]byte, part+overlap), 0
	for {
		n, err := io.ReadFull(text, buffer[kept:])
		chunk := strings.ToValidUTF8(string(buffer[:kept+n]), " ")
		if ScrubSecrets(chunk) != chunk || LeaveOutSecrets(chunk) != chunk {
			return true, nil
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		kept = copy(buffer, buffer[kept+n-overlap:kept+n])
	}
}

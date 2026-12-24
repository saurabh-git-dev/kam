package assistant

import "testing"

func TestTheLimitThatAReplyMayUse(t *testing.T) {
	normal, deep := Providers{}, Providers{Deep: true}
	if normal.MaxTokens() != 32_000 || deep.MaxTokens() != 64_000 {
		t.Fatalf("a reply may use %d tokens, and %d for research", normal.MaxTokens(), deep.MaxTokens())
	}
}

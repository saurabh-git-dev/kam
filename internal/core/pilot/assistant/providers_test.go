package assistant

import "testing"

func TestReservesTheLimitThatAReplyMayUse(t *testing.T) {
	normal, deep := Providers{}, Providers{Deep: true}
	if normal.MaxTokens() != 32_000 || deep.MaxTokens() != 64_000 {
		t.Fatalf("a reply may use %d tokens, and %d for research", normal.MaxTokens(), deep.MaxTokens())
	}
	more := deep.ReserveChat(goldenHistory, Web{}, nil) - normal.ReserveChat(goldenHistory, Web{}, nil)
	if more != deep.MaxTokens()-normal.MaxTokens() {
		t.Fatalf("research reserves %d tokens more", more)
	}
}

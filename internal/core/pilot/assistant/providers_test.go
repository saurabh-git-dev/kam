package assistant

import "testing"

func TestAReplyMayUseAllTheModelCanWrite(t *testing.T) {
	if got := maxTokens(Provider{MaxOutput: 128_000}); got != 128_000 {
		t.Fatalf("a reply may use %d tokens of the model's 128,000", got)
	}
	if got := maxTokens(Provider{}); got != unknownOutput {
		t.Fatalf("a model with no limit in the registry may use %d tokens", got)
	}
}

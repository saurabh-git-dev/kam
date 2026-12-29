package assistant

import (
	"context"
	"testing"
)

func TestQuestionKind(t *testing.T) {
	var kind string
	who := Caller{Kind: func(k string) { kind = k }}
	if _, err := setKind(context.Background(), Tools{}, who, []byte(`{"kind":"planning"}`)); err != nil || kind != "planning" {
		t.Fatalf("kind %q, %v", kind, err)
	}
	if _, err := setKind(context.Background(), Tools{}, who, []byte(`{"kind":"chitchat"}`)); err == nil || kind != "planning" {
		t.Fatal("an unknown kind was kept")
	}
	if !Quiet("question_kind") || Quiet("get_item") {
		t.Fatal("only the kind is bookkeeping")
	}
}

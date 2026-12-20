package keys

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewParses(t *testing.T) {
	id, key, hash := New()
	if !IsKey(key) || !strings.HasPrefix(key, Prefix+id+"_") {
		t.Fatalf("key %q does not start with its id %q", key, id)
	}
	got, gotHash, ok := Parse(key)
	if !ok || got != id || !bytes.Equal(gotHash, hash) {
		t.Fatalf("Parse(%q) = %q, %x, %v", key, got, gotHash, ok)
	}
	_, other, _ := New()
	if other == key {
		t.Fatal("two keys are the same")
	}
}

func TestParseRefuses(t *testing.T) {
	_, key, _ := New()
	for _, bad := range []string{"", "kam_m_", Prefix + "abc_def", strings.Replace(key, "_", "-", 2), key[:len(Prefix)+16], key + "_x", key + "!", strings.ToUpper(key)} {
		if _, _, ok := Parse(bad); ok {
			t.Errorf("Parse(%q) took it", bad)
		}
	}
}

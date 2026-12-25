package config

import (
	"strings"
	"testing"
)

func TestSecretKey(t *testing.T) {
	const fake = "b25seSBmb3IgdGVzdHMsIG5ldmVyIGEgcmVhbCBrZXk=" // "only for tests, never a real key"
	// A final line break is what a file or a secret manager adds.
	for _, good := range []string{fake, fake + "\n"} {
		if key, err := ParseSecretKey(good); err != nil || string(key) != "only for tests, never a real key" {
			t.Errorf("%q: %q, %v", good, key, err)
		}
	}
	for name, bad := range map[string]string{
		"missing":    "",
		"blank":      "  ",
		"no base64":  "a password that somebody typed!!",
		"too short":  "c2hvcnQ=",
		"too long":   "b25seSBmb3IgdGVzdHMsIG5ldmVyIGEgcmVhbCBrZXkh" + "bW9yZQ==",
		"no padding": strings.TrimRight(fake, "="),
	} {
		settings := Config{Origin: "https://example.test", SecretKey: bad}
		err := settings.CheckServer()
		if err == nil || !strings.Contains(err.Error(), "KAM_SECRET_KEY") || !strings.Contains(err.Error(), "openssl rand -base64 32") {
			t.Errorf("%s: %v", name, err)
		} else if strings.TrimSpace(bad) != "" && strings.Contains(err.Error(), bad) {
			t.Errorf("%s: the message shows the value", name)
		}
	}
}

func TestSwitchedOff(t *testing.T) {
	for value, off := range map[string]bool{"": false, "on": false, "true": false, "off": true, "OFF": true, " off ": true, "false": true, "no": false} {
		if got := switchedOff(value); got != off {
			t.Errorf("%q: off is %v, want %v", value, got, off)
		}
	}
}

func TestContentPolicy(t *testing.T) {
	const fake = "b25seSBmb3IgdGVzdHMsIG5ldmVyIGEgcmVhbCBrZXk="
	for value, want := range map[string]string{"": Enforce, Enforce: Enforce, ReportOnly: ReportOnly} {
		settings := Config{SecretKey: fake, ContentPolicy: value}
		if err := settings.CheckServer(); err != nil || settings.ContentPolicy != want {
			t.Errorf("%q: %q, %v", value, settings.ContentPolicy, err)
		}
	}
	settings := Config{SecretKey: fake, ContentPolicy: "off"}
	if err := settings.CheckServer(); err == nil || !strings.Contains(err.Error(), "KAM_CONTENT_SECURITY_POLICY") {
		t.Errorf("off: %v", err)
	}
}

func TestProviderEnv(t *testing.T) {
	t.Setenv("KAM_DEV_GITHUB_RELAY_URL", "https://relay.example/x")
	t.Setenv("KAM_SECRET_KEY", "secret")
	github := ProviderEnv("github")
	if got := github("KAM_DEV_GITHUB_RELAY_URL"); got != "https://relay.example/x" {
		t.Fatalf("its own setting: %q", got)
	}
	if got := ProviderEnv("gitlab")("KAM_DEV_GITHUB_RELAY_URL"); got != "" {
		t.Fatalf("another provider's setting: %q", got)
	}
	if got := github("KAM_SECRET_KEY"); got != "" {
		t.Fatalf("kam's own setting: %q", got)
	}
}

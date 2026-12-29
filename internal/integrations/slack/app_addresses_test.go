package slack

import "testing"

func TestAddressesOf(t *testing.T) {
	const kam, tunnel = "http://localhost:8080", "https://tunnel.example"
	for name, c := range map[string]struct {
		settings map[string]string
		want     addresses
	}{
		"none":         {nil, addresses{kam, kam, kam}},
		"callback":     {map[string]string{callbackOriginSetting: tunnel + "/"}, addresses{tunnel, kam, kam}},
		"commands":     {map[string]string{callbackOriginSetting: tunnel, commandRelaySetting: "true"}, addresses{tunnel, tunnel, kam}},
		"all":          {map[string]string{callbackOriginSetting: tunnel, commandRelaySetting: "true", interactionRelaySetting: "true"}, addresses{tunnel, tunnel, tunnel}},
		"interactions": {map[string]string{callbackOriginSetting: tunnel, interactionRelaySetting: "true"}, addresses{tunnel, kam, kam}},
		"no tunnel":    {map[string]string{commandRelaySetting: "true", interactionRelaySetting: "true"}, addresses{kam, kam, kam}},
		"plain http":   {map[string]string{callbackOriginSetting: "http://tunnel.example", commandRelaySetting: "true"}, addresses{kam, kam, kam}},
		"with a path":  {map[string]string{callbackOriginSetting: tunnel + "/x"}, addresses{kam, kam, kam}},
	} {
		if got := addressesOf(kam, func(name string) string { return c.settings[name] }); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
}

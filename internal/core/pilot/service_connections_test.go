package pilot

import (
	"testing"

	"kam/internal/core/app"
	"kam/internal/platform/outside"
)

func TestConnectionReturn(t *testing.T) {
	s := Service{App: &app.App{Origin: "https://kam.example.test"}}
	now, old := "https://kam.example.test/api/v1/pilot/connections/callback", "https://kam.example.test/api/v1/ai/connections/callback"
	for _, c := range []struct {
		app  outside.App
		want string
	}{
		{outside.App{}, now},
		{outside.App{ID: "kam-there", Redirect: now}, now},
		{outside.App{ID: "kam-there", Redirect: old}, old},
		// Saved before the app kept its address, so it was registered with the old one.
		{outside.App{ID: "typed"}, old},
	} {
		if got := s.connectionReturn(c.app); got != c.want {
			t.Errorf("%+v: %s, not %s", c.app, got, c.want)
		}
	}
}

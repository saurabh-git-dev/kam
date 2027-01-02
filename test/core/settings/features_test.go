//go:build e2e

package settings

import (
	"testing"

	"kam/test/harness"
)

func TestFeaturesAndDefaults(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	t.Run("everyone reads the features, only those with features.manage change them", func(t *testing.T) {
		var features struct {
			Cycles     bool   `json:"cycles"`
			Wiki       bool   `json:"wiki"`
			BrandColor string `json:"brandColor"`
		}
		people.Viewer.Get(t, "/api/settings/features").Want(200).JSON(&features)
		if !features.Cycles || !features.Wiki || features.BrandColor != "" {
			t.Errorf("a new kam has %+v", features)
		}
		people.Member.Do(t, "PATCH", "/api/settings/features", map[string]bool{"cycles": false}).Want(403)
		people.Admin.Do(t, "PATCH", "/api/settings/features", map[string]bool{"cycles": false}).Want(200).JSON(&features)
		if features.Cycles || !features.Wiki {
			t.Errorf("after turning cycles off: %+v", features)
		}
		c := withOnly(t, env, people.Owner, "features.manage")
		c.Do(t, "PATCH", "/api/settings/features", map[string]bool{"cycles": true}).Want(200)
		c.Post(t, "/api/settings/brand-color", map[string]string{"color": "#2563eb"}).Want(403)
	})

	t.Run("the brand colour needs brand.manage and a #rrggbb colour", func(t *testing.T) {
		people.Member.Post(t, "/api/settings/brand-color", map[string]string{"color": "#2563eb"}).Want(403)
		people.Owner.Post(t, "/api/settings/brand-color", map[string]string{"color": "blue"}).Want(422)
		people.Owner.Post(t, "/api/settings/brand-color", map[string]string{"color": "#fde047"}).Want(204)
		people.Owner.Post(t, "/api/settings/brand-color", map[string]string{"color": "#7C3AED"}).Want(204)
		var features struct {
			BrandColor string `json:"brandColor"`
		}
		people.Viewer.Get(t, "/api/settings/features").Want(200).JSON(&features)
		if features.BrandColor != "#7c3aed" {
			t.Errorf("brand colour = %q", features.BrandColor)
		}
	})

	t.Run("defaults for new people fill in what a person hasn't chosen", func(t *testing.T) {
		people.Member.Get(t, "/api/settings/defaults").Want(403)
		people.Admin.Do(t, "PATCH", "/api/settings/defaults", map[string]any{"people": map[string]any{"appearance": map[string]string{"theme": "dark", "density": "compact"}}}).Want(200)
		people.Member.Do(t, "PATCH", "/api/v1/me/preferences", map[string]any{"appearance": map[string]string{"theme": "light"}}).Want(200)
		var answer struct {
			Preferences struct {
				Appearance struct {
					Theme   string `json:"theme"`
					Density string `json:"density"`
				} `json:"appearance"`
			} `json:"preferences"`
		}
		people.Member.Get(t, "/api/v1/me/preferences").Want(200).JSON(&answer)
		if a := answer.Preferences.Appearance; a.Theme != "light" || a.Density != "compact" {
			t.Errorf("the member's appearance is %+v", a)
		}
		people.Viewer.Get(t, "/api/v1/me/preferences").Want(200).JSON(&answer)
		if answer.Preferences.Appearance.Theme != "dark" {
			t.Errorf("the viewer, who chose nothing, has %+v", answer.Preferences.Appearance)
		}
		people.Member.Do(t, "PATCH", "/api/v1/me/preferences", map[string]any{"reset": []string{"appearance.theme"}}).Want(200).JSON(&answer)
		if answer.Preferences.Appearance.Theme != "dark" {
			t.Errorf("after a reset the member has %+v", answer.Preferences.Appearance)
		}
		people.Member.Do(t, "PATCH", "/api/v1/me/preferences", map[string]any{"appearance": map[string]string{"theme": "neon"}}).Want(422)
	})

	t.Run("the last field and the last pin can be turned off, and a tooltip has lines", func(t *testing.T) {
		var answer struct {
			Preferences struct {
				Formats struct {
					Tip string `json:"tip"`
				} `json:"formats"`
				Layout struct {
					Fields  []string `json:"fields"`
					Sidebar struct {
						Pinned []string `json:"pinned"`
					} `json:"sidebar"`
				} `json:"layout"`
			} `json:"preferences"`
		}
		tip := "ddd D MMM YYYY, HH:mm:ss\n{UTC} YYYY-MM-DD HH:mm:ss [UTC]"
		chosen := map[string]any{"formats": map[string]any{"tip": tip}, "layout": map[string]any{"fields": []string{"labels"}, "sidebar": map[string]any{"pinned": []string{"p1"}}}}
		people.Member.Do(t, "PATCH", "/api/v1/me/preferences", chosen).Want(200)
		people.Member.Do(t, "PATCH", "/api/v1/me/preferences", map[string]any{"layout": map[string]any{"fields": []string{}, "sidebar": map[string]any{"pinned": []string{}}}}).Want(200)
		people.Member.Get(t, "/api/v1/me/preferences").Want(200).JSON(&answer)
		if p := answer.Preferences; len(p.Layout.Fields) != 0 || len(p.Layout.Sidebar.Pinned) != 0 || p.Formats.Tip != tip {
			t.Errorf("after turning them off the member has %+v", p)
		}
	})

	t.Run("whoever may make a project reads the presets", func(t *testing.T) {
		var presets struct {
			Presets []struct {
				Key string `json:"key"`
			} `json:"presets"`
		}
		people.Member.Get(t, "/api/settings/project-presets").Want(200).JSON(&presets)
		if len(presets.Presets) != 3 {
			t.Errorf("a new kam offers %+v", presets.Presets)
		}
		people.Viewer.Get(t, "/api/settings/project-presets").Want(403)
	})

	t.Run("the project presets can be changed and taken back", func(t *testing.T) {
		var defaults struct {
			Projects struct {
				Presets []struct {
					Key string `json:"key"`
				} `json:"presets"`
			} `json:"projects"`
		}
		people.Admin.Get(t, "/api/settings/defaults").Want(200).JSON(&defaults)
		if len(defaults.Projects.Presets) != 3 {
			t.Fatalf("presets = %+v", defaults.Projects.Presets)
		}
		one := map[string]any{"key": "ops", "name": "Ops", "statuses": []map[string]string{{"name": "Open", "group": "unstarted"}, {"name": "Closed", "group": "completed"}},
			"labels": []any{}, "fields": []any{}, "featuresOff": []string{"modules"}, "view": map[string]string{"layout": "list"}}
		people.Admin.Do(t, "PATCH", "/api/settings/defaults", map[string]any{"projects": map[string]any{"presets": []any{one}}}).Want(200).JSON(&defaults)
		if len(defaults.Projects.Presets) != 1 || defaults.Projects.Presets[0].Key != "ops" {
			t.Errorf("presets = %+v", defaults.Projects.Presets)
		}
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "OPS", "name": "Ops", "preset": "ops"}).Want(201)
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "SUP", "name": "Support", "preset": "support"}).Want(404)
		broken := map[string]any{"key": "bad", "name": "Bad", "statuses": []any{}, "labels": []any{}, "fields": []any{}, "featuresOff": []string{}, "view": map[string]string{"layout": "list"}}
		people.Admin.Do(t, "PATCH", "/api/settings/defaults", map[string]any{"projects": map[string]any{"presets": []any{broken}}}).Want(422)
		people.Admin.Do(t, "PATCH", "/api/settings/defaults", map[string]any{"reset": []string{"projects"}}).Want(200).JSON(&defaults)
		if len(defaults.Projects.Presets) != 3 {
			t.Errorf("after a reset, presets = %+v", defaults.Projects.Presets)
		}
	})
}

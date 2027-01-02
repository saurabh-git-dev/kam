package projects

import (
	"testing"

	"kam/internal/core/base"

	"github.com/google/uuid"
)

func TestBuiltInPresetsAreValid(t *testing.T) {
	defaults := ProjectDefaults{Presets: BuiltInPresets()}
	if problems := base.CheckBody(&defaults); len(problems) > 0 {
		t.Errorf("the built-in presets don't pass their own checks: %v", problems)
	}
	if problem := defaults.Problem(); problem != "" {
		t.Error(problem)
	}
	for _, key := range []string{"software", "client", "support"} {
		if _, ok := defaults.Find(key); !ok {
			t.Errorf("no preset %s", key)
		}
	}
}

func TestReadProjectDefaults(t *testing.T) {
	if got := ReadProjectDefaults([]byte(`{}`)); len(got.Presets) != 3 {
		t.Errorf("an empty document gives %d presets, want the three built-in ones", len(got.Presets))
	}
	if got := ReadProjectDefaults([]byte(`{"presets":[]}`)); len(got.Presets) != 0 {
		t.Errorf("a workspace that removed every preset gets %d", len(got.Presets))
	}
}

func TestPresetProblem(t *testing.T) {
	preset := BuiltInPresets()[1]
	preset.View.Columns = append(preset.View.Columns, PresetColumn{Name: "Lost", Statuses: []string{"Nowhere"}})
	if (ProjectDefaults{Presets: []Preset{preset}}).Problem() == "" {
		t.Error("a column of a status that the preset doesn't have passed")
	}
	if (ProjectDefaults{Presets: []Preset{BuiltInPresets()[0], BuiltInPresets()[0]}}).Problem() == "" {
		t.Error("two presets with one key passed")
	}
}

func TestPresetDisplay(t *testing.T) {
	requested, planned := uuid.New(), uuid.New()
	view := PresetView{Layout: "board", Group: "state", Columns: []PresetColumn{{"To do", []string{"Requested", "Planned"}}, {"Empty", []string{"Gone"}}}}
	display := presetDisplay(view, map[string]uuid.UUID{"Requested": requested, "Planned": planned})
	columns, _ := display["columns"].([]map[string]any)
	if len(columns) != 1 || columns[0]["id"] != requested.String() || len(columns[0]["states"].([]string)) != 2 {
		t.Errorf("columns = %v, want one column of both statuses, named by the first", columns)
	}
	if display["group"] != "state" {
		t.Errorf("display = %v", display)
	}
}

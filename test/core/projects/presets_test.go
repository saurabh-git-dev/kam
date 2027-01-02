//go:build e2e

package projects

import (
	"encoding/json"
	"slices"
	"testing"

	"kam/test/harness"
)

type presetBoard struct {
	States []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"states"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Fields []struct {
		Name string `json:"name"`
	} `json:"fields"`
	Views []struct {
		Layout         string `json:"layout"`
		ProjectDefault bool   `json:"projectDefault"`
		Display        string `json:"display"`
	} `json:"views"`
}

func featuresOff(t *testing.T, c *harness.Client, key string) []string {
	t.Helper()
	var one struct {
		FeaturesOff []string `json:"featuresOff"`
	}
	c.Get(t, "/api/v1/projects/"+key).Want(200).JSON(&one)
	return one.FeaturesOff
}

func TestProjectPresets(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	t.Run("a support project starts with the preset's statuses, labels, fields, features and view", func(t *testing.T) {
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "SUP", "name": "Support", "preset": "support"}).Want(201)
		var board presetBoard
		people.Admin.Get(t, "/api/v1/projects/SUP/board").Want(200).JSON(&board)
		var states, labels, fields []string
		for _, one := range board.States {
			states = append(states, one.Name)
		}
		for _, one := range board.Labels {
			labels = append(labels, one.Name)
		}
		for _, one := range board.Fields {
			fields = append(fields, one.Name)
		}
		if !slices.Equal(states, []string{"New", "Triaged", "In progress", "Waiting on customer", "Solved"}) {
			t.Errorf("statuses = %v", states)
		}
		if !slices.Equal(labels, []string{"Question", "Problem", "Request", "Bug"}) {
			t.Errorf("labels = %v", labels)
		}
		if !slices.Equal(fields, []string{"Customer"}) {
			t.Errorf("fields = %v", fields)
		}
		if got := featuresOff(t, people.Admin, "SUP"); !slices.Equal(got, []string{"cycles", "codeLinks"}) {
			t.Errorf("features off = %v", got)
		}
		for _, view := range board.Views {
			var display struct {
				Group string `json:"group"`
				Sort  string `json:"sort"`
			}
			_ = json.Unmarshal([]byte(view.Display), &display)
			if view.ProjectDefault && (view.Layout != "list" || display.Group != "priority" || display.Sort != "priority") {
				t.Errorf("the default view is %s %s", view.Layout, view.Display)
			}
		}
	})

	t.Run("a client project's board groups its statuses into the preset's columns", func(t *testing.T) {
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "CLI", "name": "Client", "preset": "client"}).Want(201)
		var board presetBoard
		people.Admin.Get(t, "/api/v1/projects/CLI/board").Want(200).JSON(&board)
		for _, view := range board.Views {
			if !view.ProjectDefault {
				continue
			}
			var display struct {
				Columns []struct {
					Name   string   `json:"name"`
					States []string `json:"states"`
				} `json:"columns"`
			}
			_ = json.Unmarshal([]byte(view.Display), &display)
			if len(display.Columns) != 4 || display.Columns[0].Name != "To do" || len(display.Columns[0].States) != 2 {
				t.Errorf("the columns are %+v", display.Columns)
			}
		}
	})

	t.Run("an unknown preset, or a preset with a copy, is refused", func(t *testing.T) {
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "NOP", "name": "None", "preset": "nothing"}).Want(404)
		people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "TWO", "name": "Two", "preset": "software", "copyFrom": harness.Project}).Want(422)
		if slices.Contains(keys(t, people.Admin), "NOP") {
			t.Error("a project was made from an unknown preset")
		}
	})

	t.Run("only those who manage a project turn its features off", func(t *testing.T) {
		ete := "/api/v1/projects/" + harness.Project
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Post(t, ete, map[string]any{"featuresOff": []string{"modules"}}).Want(404)
		}
		people.Admin.Post(t, ete, map[string]any{"featuresOff": []string{"modules", "cycles", "modules"}}).Want(204)
		if got := featuresOff(t, people.Viewer, harness.Project); !slices.Equal(got, []string{"cycles", "modules"}) {
			t.Errorf("features off = %v", got)
		}
		people.Admin.Post(t, ete, map[string]any{"name": "Only the name"}).Want(204)
		if got := featuresOff(t, people.Admin, harness.Project); len(got) != 2 {
			t.Errorf("a change of the name changed the features: %v", got)
		}
		people.Admin.Post(t, ete, map[string]any{"featuresOff": []string{"wiki"}}).Want(422)
	})
}

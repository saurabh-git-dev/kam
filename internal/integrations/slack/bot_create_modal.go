package slack

import (
	"context"
	"encoding/json"
	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
	"strings"

	"github.com/google/uuid"
)

type CreateMetadata struct {
	ThreadSource
	Project string   `json:"project,omitempty"`
	Files   []string `json:"files,omitempty"`
}

var slackCreateProjectFields = []struct{ id, label string }{
	{"status", "Status"}, {"assignee", "Assignee"}, {"module", "Module"},
	{"cycle", "Cycle"}, {"labels", "Labels"}, {"parent", "Parent work item"},
}

func NamedOption(value, label string) support.H {
	return support.H{"text": kit.Plain(support.Cut(label, 75)), "value": value}
}

func slackPriorityOptions() []support.H {
	return []support.H{NamedOption("none", "None"), NamedOption("low", "Low"), NamedOption("medium", "Medium"), NamedOption("high", "High"), NamedOption("urgent", "Urgent")}
}

func ProjectOption(project host.Project) support.H {
	return NamedOption(project.Key, project.Key+" · "+project.Name)
}

func slackCreateChoiceInput(id, label string, options []support.H, optional, multi bool) support.H {
	element := support.H{"action_id": id, "placeholder": kit.Plain("Choose " + strings.ToLower(label))}
	if len(options) > slackStaticOptionLimit {
		element["type"], element["min_query_length"] = "external_select", 0
		if multi {
			element["type"] = "multi_external_select"
		}
	} else {
		element["type"], element["options"] = "static_select", options
		if multi {
			element["type"] = "multi_static_select"
		}
	}
	return support.H{"type": "input", "block_id": id, "label": kit.Plain(label), "optional": optional, "element": element}
}

// fillSlackForm sets starting values for text fields and fixed choices. Values that are not offered are ignored.
func fillSlackForm(blocks []support.H, values map[string]string) {
	for _, block := range blocks {
		id, _ := block["block_id"].(string)
		element, _ := block["element"].(support.H)
		value := values[id]
		if value == "" || element == nil || id == "project" {
			continue
		}
		if element["type"] == "plain_text_input" {
			element["initial_value"] = value
			continue
		}
		if element["type"] == "datepicker" {
			element["initial_date"] = value
			continue
		}
		// A multiple choice takes its values separated by commas.
		options, _ := element["options"].([]support.H)
		var chosen []support.H
		for _, option := range options {
			for wanted := range strings.SplitSeq(value, ",") {
				if option["value"] == wanted {
					chosen = append(chosen, option)
				}
			}
		}
		if len(chosen) > 0 && element["type"] == "multi_static_select" {
			element["initial_options"] = chosen
		} else if len(chosen) > 0 {
			element["initial_option"] = chosen[0]
		}
	}
}

func (h Hub) CreateView(ctx context.Context, actor uuid.UUID, metadata CreateMetadata, initialTitle string) (support.H, error) {
	projects, err := h.as(actor).Items.WritableProjects(ctx, nil, "")
	if err != nil {
		return nil, err
	}
	if len(projects) == 0 {
		return nil, ErrNoWritableProject
	}
	if metadata.Project == "" && len(projects) == 1 {
		metadata.Project = projects[0].Key
	}
	var selected host.Project
	projectOptions := make([]support.H, 0, min(len(projects), slackStaticOptionLimit+1))
	for _, project := range projects {
		if len(projectOptions) <= slackStaticOptionLimit {
			projectOptions = append(projectOptions, ProjectOption(project))
		}
		if project.Key == metadata.Project {
			selected = project
		}
	}
	if metadata.Project != "" && selected.Key == "" {
		return nil, ErrNoWritableProject
	}
	projectInput := slackCreateChoiceInput("project", "Project", projectOptions, false, false)
	projectInput["dispatch_action"] = len(projects) > 1
	if selected.Key != "" {
		projectInput["element"].(support.H)["initial_option"] = ProjectOption(selected)
	}

	description := slackRichInput("description", "Description", "Write a description.", selected.Key)
	description["optional"] = true
	priorities := slackPriorityOptions()
	priority := slackCreateChoiceInput("priority", "Priority", priorities, true, false)
	priority["element"].(support.H)["initial_option"] = priorities[0]
	blocks := []support.H{projectInput, slackTextInput("title", "Title", support.Cut(initialTitle, 250), 250, false), description, priority, slackDateInput("Choose a day")}
	if selected.Key != "" {
		choices, err := h.as(actor).Items.Choices(ctx, nil, selected.Key, "", "", slackStaticOptionLimit+1)
		if err != nil {
			return nil, err
		}
		byField := make(map[string][]support.H)
		for _, choice := range choices {
			byField[choice.Field] = append(byField[choice.Field], Option(choice.ID.String(), choice.Name))
		}
		for _, field := range slackCreateProjectFields {
			options := byField[field.id]
			if len(options) == 0 {
				continue
			}
			// Project-specific IDs reset old selections while keeping the shared inputs intact.
			block := slackCreateChoiceInput(field.id+"_"+selected.Key, field.label, options, field.id != "status", field.id == "labels")
			if field.id == "status" {
				for _, choice := range choices {
					if choice.Field == field.id && choice.ID == selected.StateID {
						block["element"].(support.H)["initial_option"] = Option(choice.ID.String(), choice.Name)
						break
					}
				}
				if len(options) > slackStaticOptionLimit && block["element"].(support.H)["initial_option"] == nil {
					block["optional"] = true
				}
			}
			blocks = append(blocks, block)
		}
	}
	if selected.Key == "" {
		blocks = append(blocks, support.H{"type": "context", "elements": []support.H{kit.Plain("Choose a project to show its work item fields.")}})
	}
	if len(metadata.Files) > 0 {
		blocks = append(blocks, slackFilesChoice(metadata.Files))
	}
	if metadata.ThreadSource.Valid() {
		blocks = append(blocks, slackUpdatesChoice())
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	return support.H{"type": "modal", "title": kit.Plain("Create work item"), "callback_id": createAction, "close": kit.Plain("Cancel"),
		"submit": kit.Plain("Create"), "blocks": blocks, "private_metadata": string(encoded)}, nil
}

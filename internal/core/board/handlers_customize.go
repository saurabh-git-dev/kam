package board

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/icon"
	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var labelColor = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func (s Handlers) CreateLabel(c *gin.Context) {
	p := base.Me(c)
	var input CreateLabelInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Icon == "" {
		input.Icon = "tag"
	}
	if base.Refuse(c, append(problems, workflowProblems(input.Name, input.Color)...)...) {
		return
	}
	id, err := s.Queries.CreateLabel(c.Request.Context(), queries.CreateLabelParams{Key: c.Param("key"), Actor: p.ID, Name: strings.TrimSpace(input.Name), Color: input.Color, Icon: input.Icon})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	base.Created(c, boardAddress(c), CreateLabelAnswer{ID: id})
}

func (s Handlers) CreateState(c *gin.Context) {
	p := base.Me(c)
	var input CreateStateInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Icon == "" {
		input.Icon = "circle"
	}
	if input.Color == "" {
		input.Color = "#64748b"
	}
	problems = append(problems, workflowProblems(input.Name, input.Color)...)
	if base.Refuse(c, append(problems, aliasProblems(input.Aliases)...)...) {
		return
	}
	aliases := normalizeStateAliases(input.Aliases)
	id, err := s.Queries.CreateState(c.Request.Context(), queries.CreateStateParams{Key: c.Param("key"), Actor: p.ID, Name: strings.TrimSpace(input.Name), Grp: input.Group, Color: input.Color, Icon: input.Icon, Aliases: aliases})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	base.Created(c, boardAddress(c), CreateStateAnswer{ID: id})
}

// boardAddress reads the project's board, which lists its states, labels, cycles and modules: no address reads one.
func boardAddress(c *gin.Context) string {
	return "/api/v1/projects/" + c.Param("key") + "/board"
}

// workflowProblems are what the tags of a state or label cannot say: a name that is more than spaces, and a color
// such as #64748b. An empty color is left out.
func workflowProblems(name, color string) []base.FieldError {
	var wrong []base.FieldError
	if strings.TrimSpace(name) == "" {
		wrong = append(wrong, base.FieldError{Pointer: "#/name", Detail: "Give this."})
	}
	if color != "" && !labelColor.MatchString(color) {
		wrong = append(wrong, base.FieldError{Pointer: "#/color", Detail: "Use a color such as #64748b."})
	}
	return wrong
}

// aliasProblems names each alias that is too long or holds a comma or quotes, once its spaces are tidied.
func aliasProblems(aliases []string) []base.FieldError {
	var wrong []base.FieldError
	for i, raw := range aliases {
		alias := strings.Join(strings.Fields(raw), " ")
		if utf8.RuneCountInString(alias) > 80 || strings.ContainsAny(alias, ",\"“”") {
			wrong = append(wrong, base.FieldError{Pointer: "#/aliases/" + strconv.Itoa(i), Detail: "Use at most 80 characters, without commas or quotes."})
		}
	}
	return wrong
}

// normalizeStateAliases tidies aliases that aliasProblems accepted: lower case, single spaces, each once.
func normalizeStateAliases(aliases []string) []string {
	if aliases == nil {
		return nil
	}
	result := make([]string, 0, len(aliases))
	for _, raw := range aliases {
		alias := strings.ToLower(strings.Join(strings.Fields(raw), " "))
		if alias != "" && !slices.Contains(result, alias) {
			result = append(result, alias)
		}
	}
	return result
}

func (s Handlers) RestoreLabels(c *gin.Context) {
	p := base.Me(c)
	count, err := s.Queries.RestoreLabels(c.Request.Context(), queries.RestoreLabelsParams{Key: c.Param("key"), Actor: p.ID})
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.JSON(200, RestoreLabelsAnswer{Restored: count})
}

// CreateLabelInput is what CreateLabel reads.
type CreateLabelInput struct {
	Name  string `json:"name,omitempty" check:"required,max=120"`
	Color string `json:"color,omitempty" check:"required,max=7"`
	Icon  string `json:"icon,omitempty" enum:"@icon"`
}

// CreateStateInput is what CreateState reads.
type CreateStateInput struct {
	Name    string   `json:"name,omitempty" check:"required,max=120"`
	Group   string   `json:"group,omitempty" check:"required" enum:"backlog,unstarted,started,completed,cancelled"`
	Color   string   `json:"color,omitempty" check:"max=7"`
	Icon    string   `json:"icon,omitempty" enum:"@icon"`
	Aliases []string `json:"aliases,omitempty" check:"max=20"`
}

// CreateLabelAnswer is what CreateLabel answers.
type CreateLabelAnswer struct {
	ID uuid.UUID `json:"id"`
}

// CreateStateAnswer is what CreateState answers.
type CreateStateAnswer struct {
	ID uuid.UUID `json:"id"`
}

// RestoreLabelsAnswer is what RestoreLabels answers.
type RestoreLabelsAnswer struct {
	Restored int32 `json:"restored"`
}

// Icons answers every icon statuses, labels and views can use, with its emoji, group and search words, for pickers.
func (s Handlers) Icons(c *gin.Context) {
	all := make([]IconInfo, len(icon.All))
	for i, one := range icon.All {
		all[i] = IconInfo{Name: one.Name, Emoji: one.Emoji, Group: string(one.Group), Words: one.Words}
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(200, IconsAnswer{Icons: all})
}

// IconInfo is one icon of the table.
type IconInfo struct {
	Name  string `json:"name" enum:"@icon"`
	Emoji string `json:"emoji" doc:"What Slack shows in its place."`
	Group string `json:"group" doc:"Where the picker shows it."`
	Words string `json:"words" doc:"Everyday words the picker finds it by."`
}

// IconsAnswer is what Icons answers.
type IconsAnswer struct {
	Icons []IconInfo `json:"icons"`
}

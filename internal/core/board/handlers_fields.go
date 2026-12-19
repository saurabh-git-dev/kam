package board

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"kam/internal/core/base"
	"kam/internal/core/board/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) SaveField(c *gin.Context) {
	var in SaveFieldInput
	problems, ok := base.Read(c, &in, 65536)
	if !ok {
		return
	}
	in.Name, in.Hint = strings.Join(strings.Fields(in.Name), " "), strings.TrimSpace(in.Hint)
	if in.Name == "" {
		problems = append(problems, base.FieldError{Pointer: "#/name", Detail: "Give the field a name of up to 40 characters."})
	}
	id := uuid.Nil
	if typed := c.Param("id"); typed != "" {
		var err error
		if id, err = uuid.Parse(typed); err != nil {
			base.Problem(c, base.NotFound, "")
			return
		}
	} else if in.Kind == "" {
		problems = append(problems, base.FieldError{Pointer: "#/kind", Detail: "Give this."})
	}
	names := map[string]bool{}
	for i, one := range in.Options {
		name := strings.Join(strings.Fields(one.Name), " ")
		low := strings.ToLower(name)
		if name == "" || names[low] {
			problems = append(problems, base.FieldError{Pointer: "#/options/" + strconv.Itoa(i) + "/name", Detail: "Give each choice a different name of up to 60 characters."})
		}
		names[low], in.Options[i].Name = true, name
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		kind := in.Kind
		var err error
		if id == uuid.Nil {
			id, err = q.AddProjectField(ctx, queries.AddProjectFieldParams{Key: c.Param("key"), Actor: base.Me(c).ID, Name: in.Name, Kind: kind, Hint: in.Hint})
		} else {
			kind, err = q.EditProjectField(ctx, queries.EditProjectFieldParams{Key: c.Param("key"), Actor: base.Me(c).ID, ID: id, Name: in.Name, Hint: in.Hint, Position: in.Position, Archived: in.Archived})
		}
		if err != nil || kind != "choice" && kind != "choices" || in.Options == nil {
			return err
		}
		if len(in.Options) == 0 {
			return support.Kept("Add at least one choice.")
		}
		raw, err := json.Marshal(in.Options)
		if err != nil {
			return err
		}
		return q.SaveFieldOptions(ctx, queries.SaveFieldOptionsParams{FieldID: id, Options: raw})
	})
	var kept support.Kept
	switch {
	case errors.As(err, &kept):
		base.Fields(c, string(kept), base.FieldError{Pointer: "#/options", Detail: string(kept)})
	case errors.Is(err, pgx.ErrNoRows):
		base.Problem(c, base.NotFound, "You cannot change the fields of this project, or it has 30 already.")
	case err != nil:
		base.PlanningError(c, err)
	case c.Param("id") == "":
		base.Created(c, boardAddress(c), SaveFieldAnswer{ID: id})
	default:
		c.JSON(200, SaveFieldAnswer{ID: id})
	}
}

// SaveFieldInput is what SaveField reads.
type SaveFieldInput struct {
	Name string `json:"name,omitempty" check:"required,max=40"`
	// Kind is needed for a new field only; an existing one keeps its own.
	Kind     string        `json:"kind,omitempty" enum:"text,number,date,choice,choices,person,checkbox,link"`
	Hint     string        `json:"hint,omitempty" check:"max=200"`
	Options  []FieldOption `json:"options,omitempty" check:"max=100"`
	Position int32         `json:"position,omitempty" check:"min=0"`
	Archived bool          `json:"archived,omitempty"`
}

// SaveFieldAnswer is what SaveField answers.
type SaveFieldAnswer struct {
	ID uuid.UUID `json:"id"`
}

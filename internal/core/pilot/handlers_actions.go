package pilot

import (
	"encoding/json"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"kam/internal/core/base"
	"kam/internal/core/items"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) ListActions(c *gin.Context) {
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if session.Locked {
		base.List(c, []ShownAction{}, "")
		return
	}
	actions, err := s.Service.SessionActions(c.Request.Context(), session.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, actions, "")
}

func (s Handlers) openSession(c *gin.Context) (queries.SessionRow, bool) {
	session, err := s.ownSession(c)
	if err != nil {
		base.ItemError(c, err)
		return session, false
	}
	if session.Locked {
		aiError(c, Refusal{Status: 409, Message: "This chat is locked, because you no longer have access to a project it has read."})
		return session, false
	}
	return session, true
}

// DecideActions applies, dismisses or undoes Pilot's actions, or shows them with current values. Each one succeeds
// or fails by itself, and a refusal may offer something else to do.
func (s Handlers) DecideActions(c *gin.Context) {
	var input DecideActionsInput
	wrong, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	if !items.ValidBulkIDs(input.IDs) {
		wrong = append(wrong, base.FieldError{Pointer: "#/ids", Detail: "Give each action once, by its id."})
	}
	if base.Refuse(c, wrong...) {
		return
	}
	session, ok := s.openSession(c)
	if !ok {
		return
	}
	person := base.Me(c)
	problems, offers := map[string]string{}, map[string]string{}
	for _, id := range input.IDs {
		d := Deciding{Actor: person.ID, Files: s.Service}
		d.Take, d.Chosen = input.Take[id]
		err := s.Tx(c.Request.Context(), func(tx pgx.Tx) error {
			d.Q, d.Tx = s.Queries.WithTx(tx), tx
			return d.Decide(c.Request.Context(), session.ID, id, input.Action)
		})
		if err == nil {
			continue
		}
		d.Failed(c.Request.Context())
		problem := NotSaved(err)
		if problem == "" {
			log.Printf("An action of Pilot could not be saved: %v", err)
			problem = product.Name + " could not save this. Try again."
		}
		problems[id.String()] = problem
		if offer := OfferOf(err); offer != "" {
			offers[id.String()] = offer
		}
	}
	c.JSON(200, DecideActionsAnswer{Problems: problems, Offers: offers})
}

// EditAction lets the person change the text of a suggestion before applying it. Fields keep their positions.
func (s Handlers) EditAction(c *gin.Context) {
	id, err := uuid.Parse(c.Param("action"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input EditActionInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	if input.Comment != nil && strings.TrimSpace(*input.Comment) == "" {
		problems = append(problems, base.FieldError{Pointer: "#/comment", Detail: "Write a comment."})
	}
	if input.Title != nil {
		*input.Title = strings.Join(strings.Fields(*input.Title), " ")
		if *input.Title == "" || utf8.RuneCountInString(*input.Title) > 250 {
			problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give it a title of up to 250 characters."})
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	session, ok := s.openSession(c)
	if !ok {
		return
	}
	person := base.Me(c)
	given := map[string]*string{"title": input.Title, "description": input.Description, "comment": input.Comment}
	err = s.Tx(c.Request.Context(), func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		d := Deciding{Q: q, Tx: tx}
		row, fields, err := d.Lock(c.Request.Context(), session.ID, id)
		if err != nil {
			return err
		}
		if row.Status != "open" {
			return RefusedAction("This card can no longer be changed.")
		}
		people, err := q.ChangeChoices(c.Request.Context(), queries.ChangeChoicesParams{Key: row.ProjectKey, Actor: person.ID})
		if err != nil {
			return err
		}
		for i, field := range fields {
			text := given[field.Name]
			if text == nil {
				continue
			}
			fields[i].New = strings.TrimSpace(*text)
			if field.Name != "title" {
				if fields[i].New, err = items.Refer(c.Request.Context(), tx, person.ID, engine.Mention(people, fields[i].New)); err != nil {
					return err
				}
			}
			if utf8.RuneCountInString(fields[i].New) > items.ItemTextLimit {
				return RefusedAction("This text is too long.")
			}
		}
		changed, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		return q.RenewAction(c.Request.Context(), queries.RenewActionParams{ID: id, Input: changed})
	})
	if refused, ok := errors.AsType[RefusedAction](err); ok {
		aiError(c, Refusal{Status: 409, Message: string(refused)})
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

type DecideActionsInput struct {
	Action string      `json:"action" check:"required" enum:"apply,dismiss,undo,undo_anyway,refresh" doc:"refresh shows the card with the values the work has now; undo_anyway also undoes what others changed since."`
	IDs    []uuid.UUID `json:"ids,omitempty" check:"required,max=20" doc:"Each once."`
	// Take lists the positions of the ticked fields. Without it, everything but the optional fields is saved.
	Take map[uuid.UUID][]int `json:"take,omitempty" check:"max=1600"`
}

type EditActionInput struct {
	Title       *string `json:"title,omitempty" check:"max=10000" doc:"1 to 250 characters once spaces are tidied."`
	Description *string `json:"description,omitempty" check:"max=10000"`
	Comment     *string `json:"comment,omitempty" check:"max=10000" doc:"Not only spaces."`
}

type DecideActionsAnswer struct {
	Problems map[string]string `json:"problems"`
	// Offers say what the person can do instead of a refused action: ask_again or show_current.
	Offers map[string]string `json:"offers"`
}

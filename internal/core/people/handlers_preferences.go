package people

import (
	"encoding/json"

	"kam/internal/core/base"
	"kam/internal/core/people/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type PreferencesAnswer struct {
	Preferences Preferences `json:"preferences" doc:"What counts for the reader: their own choices over the workspace's defaults."`
	Own         Preferences `json:"own" doc:"What the reader chose themselves."`
	Defaults    Preferences `json:"defaults" doc:"What the workspace gives everyone who hasn't chosen."`
}

type ChangePreferencesInput struct {
	Preferences
	Reset []string `json:"reset,omitempty" check:"max=50" doc:"Dotted paths, such as appearance.theme, to take back to the workspace's default."`
}

func (s Handlers) ShowPreferences(c *gin.Context) {
	row, err := s.Queries.PersonPreferences(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.Fail(c, err)
		return
	}
	s.answerPreferences(c, row.Own, row.Defaults)
}

// ChangePreferences merges what is sent into the reader's own preferences: objects key by key, lists and values whole.
func (s Handlers) ChangePreferences(c *gin.Context) {
	var input ChangePreferencesInput
	problems, ok := base.Read(c, &input, 256<<10)
	if !ok || base.Refuse(c, problems...) {
		return
	}
	ctx, me := c.Request.Context(), base.Me(c).ID
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		stored, err := q.LockPersonPreferences(ctx, me)
		if err != nil {
			return err
		}
		current, _ := ReadPreferences(stored)
		merged, err := MergePreferences(current, input.Preferences, input.Reset)
		if err != nil {
			return err
		}
		document, err := json.Marshal(merged)
		if err != nil {
			return err
		}
		return q.SavePersonPreferences(ctx, queries.SavePersonPreferencesParams{PersonID: me, Preferences: document})
	})
	if err != nil {
		base.Fail(c, err)
		return
	}
	s.ShowPreferences(c)
}

func (s Handlers) answerPreferences(c *gin.Context, own, defaults []byte) {
	mine, _ := ReadPreferences(own)
	given, _ := ReadPreferences(defaults)
	c.JSON(200, PreferencesAnswer{Preferences: Effective(given, mine), Own: mine, Defaults: given})
}

package pilot

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"kam/internal/core/base"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Instructions are what the people who run this kam tell Pilot, and the fixed rules they add to.
func (s Handlers) Instructions(c *gin.Context) {
	settings, err := s.Queries.AISettings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, InstructionsAnswer{Chats: settings.ChatInstructions, Summaries: settings.SummaryInstructions, Most: assistant.MaxInstructions, Rules: assistant.Rules()})
}

func (s Handlers) SaveInstructions(c *gin.Context) {
	var input SaveInstructionsInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	for i, one := range []*string{&input.Chats, &input.Summaries} {
		*one = strings.TrimSpace(strings.ReplaceAll(*one, "\r\n", "\n"))
		at := []string{"#/chats", "#/summaries"}[i]
		switch {
		case utf8.RuneCountInString(*one) > assistant.MaxInstructions:
			problems = append(problems, base.FieldError{Pointer: at, Detail: "Instructions can have " + strconv.Itoa(assistant.MaxInstructions) + " characters at most."})
		case support.ScrubSecrets(*one) != *one:
			problems = append(problems, base.FieldError{Pointer: at, Detail: "This seems to hold a password or a key. It would be sent to the AI provider with every question, so it was not saved."})
		}
	}
	if base.Refuse(c, problems...) {
		return
	}
	if s.SettingsChange(c, "Changed the instructions for Pilot", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		old, err := q.AISettings(ctx)
		if err != nil {
			return "", err
		}
		var changed []string
		for _, one := range []struct{ name, before, after string }{{"Chats", old.ChatInstructions, input.Chats}, {"Summaries", old.SummaryInstructions, input.Summaries}} {
			if one.before == one.after {
				continue
			}
			text := "removed"
			if one.after != "" {
				text = support.Cut(strings.Join(strings.Fields(one.after), " "), 400)
			}
			changed = append(changed, one.name+": "+text)
		}
		return strings.Join(changed, " · "), q.SetAIInstructions(ctx, queries.SetAIInstructionsParams{Chats: input.Chats, Summaries: input.Summaries})
	}) {
		c.Status(204)
	}
}

// RateAnswer keeps what the person thinks of an answer, or takes it back when Good is left out.
func (s Handlers) RateAnswer(c *gin.Context) {
	message, err := strconv.ParseInt(c.Param("message"), 10, 64)
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input RateAnswerInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Note = support.ScrubSecrets(strings.TrimSpace(input.Note)); utf8.RuneCountInString(input.Note) > 500 {
		problems = append(problems, base.FieldError{Pointer: "#/note", Detail: "Use at most 500 characters."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	chat, err := s.ownChat(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	ctx, me := c.Request.Context(), base.Me(c).ID
	if input.Good == nil {
		err = s.Queries.UnrateAnswer(ctx, queries.UnrateAnswerParams{Message: message, Chat: chat.ID, Actor: me})
	} else {
		if *input.Good {
			input.Reason = ""
		}
		var count int64
		count, err = s.Queries.RateAnswer(ctx, queries.RateAnswerParams{Message: message, Chat: chat.ID, Actor: me, Good: *input.Good, Reason: input.Reason, Note: input.Note})
		if err == nil && count == 0 {
			base.Problem(c, base.NotFound, "")
			return
		}
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SaveInstructionsInput is what SaveInstructions reads.
type SaveInstructionsInput struct {
	Chats     string `json:"chats,omitempty" check:"max=8000" doc:"Up to 4000 characters once line ends and outer spaces are tidied."`
	Summaries string `json:"summaries,omitempty" check:"max=8000" doc:"Up to 4000 characters once line ends and outer spaces are tidied."`
}

// RateAnswerInput is what RateAnswer reads.
type RateAnswerInput struct {
	Good   *bool  `json:"good,omitempty"`
	Reason string `json:"reason,omitempty" enum:"wrong,missing,long,other"`
	Note   string `json:"note,omitempty" check:"max=4000" doc:"Up to 500 characters once outer spaces are tidied."`
}

// InstructionsAnswer is what Instructions answers.
type InstructionsAnswer struct {
	Chats     string           `json:"chats"`
	Summaries string           `json:"summaries"`
	Most      int              `json:"most"`
	Rules     []assistant.Rule `json:"rules"`
}

package pilot

import (
	"errors"

	"kam/internal/core/pilot/assistant"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// writeItemNote reads all of a discussion in one call, or in parts when it is too long for one. When a part fails, so
// does the summary.
func (s Handlers) writeItemNote(c *gin.Context, who assistant.Caller, project pgtype.UUID, source assistant.ItemSource, own string) (note assistant.ItemNote, err error) {
	today := s.Service.Today(c.Request.Context(), who.Person)
	ask := func(request assistant.Request) (string, error) {
		return s.askClaude(c, who, project, "item_summary", request)
	}
	summarize := func(request assistant.Request) (note assistant.ItemNote, err error) {
		body, err := ask(request)
		if err != nil {
			return note, err
		}
		if note, err = assistant.ParseItemNote(body); err != nil {
			return note, errUnreadable
		}
		note.Since = ""
		return note, nil
	}
	// One call reads what fits the summary models' windows; a longer discussion goes in parts of a third of that.
	room, err := s.Service.summaryRoom(c.Request.Context())
	if err != nil {
		return note, err
	}
	if room == 0 || source.Short(room) {
		note, err = summarize(assistant.ItemSummary(source.Text(), own, today))
		if !errors.Is(err, errTooLong) {
			return note, err
		}
	}
	parts := source.Split(max(room/3, 1))
	older := parts.Older()
	if err != nil && len(older) == 0 {
		return note, err
	}
	notes := make([]assistant.Notes, len(older))
	for i := range older {
		body, err := ask(parts.NotesOn(i, own, today))
		if err != nil {
			return note, err
		}
		if notes[i], err = assistant.ParseNotes(body); err != nil {
			return note, errUnreadable
		}
	}
	if note, err = summarize(parts.Summary(notes, own, today)); err != nil {
		return note, err
	}
	note.Since = parts.Since()
	return note, nil
}

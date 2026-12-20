package board

import (
	"context"
	"slices"

	"kam/internal/contracts/bot"
	"kam/internal/core/app"
	"kam/internal/core/board/queries"

	"github.com/google/uuid"
)

// Service is the board's rules, for its handlers and for whoever else shows a board.
type Service struct {
	*app.App
	Queries *queries.Queries
	// Bots are the kinds of bots, for the @ picker. The bots area gives them.
	Bots interface{ Kinds() []bot.Bot }
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

// boardPeople are those the pickers of a project offer, with the bots that can be mentioned there.
func (s Service) boardPeople(ctx context.Context, key string, actor uuid.UUID) ([]queries.BoardPeopleRow, error) {
	in := queries.BoardPeopleParams{Key: key, Actor: actor, Mentionable: []string{}, Delegated: []string{}}
	kinds := map[string]bot.Bot{}
	for _, one := range s.Bots.Kinds() {
		if one.Mentionable {
			kinds[one.Key] = one
			in.Mentionable = append(in.Mentionable, one.Key)
			if one.Access == bot.Delegated {
				in.Delegated = append(in.Delegated, one.Key)
			}
		}
	}
	rows, err := s.Queries.BoardPeople(ctx, in)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(row queries.BoardPeopleRow) bool {
		kind := kinds[row.BotKey]
		return kind.Access == bot.Delegated && kind.Offered != nil && !kind.Offered(ctx, key, actor)
	}), nil
}

package wiki

import (
	"context"

	"kam/internal/core/wiki/queries"

	"github.com/jackc/pgx/v5"
)

type (
	SearchWikiParams = queries.SearchWikiParams
	SearchWikiRow    = queries.SearchWikiRow
	WikiPageParams   = queries.WikiPageParams
	WikiPageRow      = queries.WikiPageRow
)

// Shared pages are open to everyone who can read the wiki, private ones to one person. doc holds each page's words,
// weighted title first. It reads in a transaction of its own, which lets titles with a misspelled word match. Given
// something that can't start one, it finds only the closer misspellings.
func SearchWiki(ctx context.Context, db queries.DBTX, arg SearchWikiParams) ([]SearchWikiRow, error) {
	starter, ok := db.(interface {
		Begin(context.Context) (pgx.Tx, error)
	})
	if !ok {
		return queries.New(db).SearchWiki(ctx, arg)
	}
	tx, err := starter.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := queries.New(tx)
	if err := q.LoosenTitleTrigrams(ctx); err != nil {
		return nil, err
	}
	return q.SearchWiki(ctx, arg)
}

func WikiPage(ctx context.Context, db queries.DBTX, arg WikiPageParams) (WikiPageRow, error) {
	return queries.New(db).WikiPage(ctx, arg)
}

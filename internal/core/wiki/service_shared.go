package wiki

// What other parts of kam may read and change in wiki. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

	"kam/internal/core/wiki/queries"
)

type (
	SearchWikiParams = queries.SearchWikiParams
	SearchWikiRow    = queries.SearchWikiRow
	WikiPageParams   = queries.WikiPageParams
	WikiPageRow      = queries.WikiPageRow
)

// Shared pages are open to everyone who can read the wiki, private ones to one person. doc holds each page's words,
// weighted title first (ATL-224).
func SearchWiki(ctx context.Context, db queries.DBTX, arg SearchWikiParams) ([]SearchWikiRow, error) {
	return queries.New(db).SearchWiki(ctx, arg)
}

func WikiPage(ctx context.Context, db queries.DBTX, arg WikiPageParams) (WikiPageRow, error) {
	return queries.New(db).WikiPage(ctx, arg)
}

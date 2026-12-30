package database

import "strings"

// addComments is the SQL that adds a comment for every row of rows, as items.AddComment does: the comment and its row
// in the log, with one id. rows gives item_id, author, body and at, and may give reply_to and answers.
func addComments(rows string) string {
	return `WITH x AS (` + rows + `), n AS (SELECT nextval(pg_get_serial_sequence('item_activities','id')) AS id,x.* FROM x),
 c AS (INSERT INTO item_comments(id,item_id,author_id,body,created_at,reply_to,answers) SELECT id,item_id,author,body,at,` + optional(rows, "reply_to") + `,` + optional(rows, "answers") + ` FROM n)
INSERT INTO item_activities(id,item_id,actor_id,field,new_value,comment_id,created_at) OVERRIDING SYSTEM VALUE
SELECT id,item_id,author,'comment',body,id,at FROM n RETURNING id::text`
}

// addComment is addComments for one comment of $1 by $2 that says $3, now.
const addComment = `WITH n AS (SELECT nextval(pg_get_serial_sequence('item_activities','id')) AS id,text_mentions($1,$2,$3,'','{}') AS mentions),
 c AS (INSERT INTO item_comments(id,item_id,author_id,body,mentions) SELECT id,$1,$2,$3,mentions FROM n)
INSERT INTO item_activities(id,item_id,actor_id,field,new_value,comment_id,mentions) OVERRIDING SYSTEM VALUE SELECT id,$1,$2,'comment','',id,mentions FROM n RETURNING id`

func optional(rows, column string) string {
	if strings.Contains(rows, column) {
		return column
	}
	return "NULL::bigint"
}

package database

import (
	"strings"
	"testing"

	"kam/internal/database/migration"
)

// The migration that moves linked conversations into the discussion tables keeps every link, a link's updates as a
// subscription to its thread, and the posts that wait; its way down puts them back, and refuses while messages are
// stored.
func TestDiscussionsMove(t *testing.T) {
	c := newDiscussionTest(t, "DISCUSSION_MOVE")
	ctx := t.Context()
	state, assignee := c.change("state", ""), c.change("assignee", "")
	var comment int64
	if err := c.db.QueryRow(ctx, addComment, c.item, c.owner, "A note").Scan(&comment); err != nil {
		t.Fatal(err)
	}
	// back takes migrations back until the newest applied one is last.
	back := func(last string) error {
		for {
			applied, err := migration.Applied(ctx, c.db)
			if err != nil || applied[len(applied)-1] == last {
				return err
			}
			if err := migration.Run(ctx, c.db, true); err != nil {
				return err
			}
		}
	}
	const before = "core/0028"
	if err := back(before); err != nil {
		t.Fatal(err)
	}
	c.exec(`INSERT INTO external_conversation_objects(provider,channel,thread,message)
 VALUES ('chatkind','C1','100.1',''),('chatkind','C1','300.1','300.5'),('otherkind','C2','200.1','')`)
	object := "(SELECT id FROM external_conversation_objects WHERE thread=$2)"
	link := "INSERT INTO item_external_conversation_links(item_id,object_id,linked_by,linked_at,updates_by) SELECT $1," + object + ",$3,'2026-01-02 03:04:05+00',$4"
	c.exec(link, c.item, "100.1", c.owner, c.owner)
	c.exec(link, c.item, "300.1", c.viewer, nil)
	c.exec(link, c.item, "200.1", c.owner, nil)
	post := "INSERT INTO external_conversation_posts(item_id,object_id,activity_id,shared_by,due_at,attempts,sent_at) SELECT $1," + object + ",$3,$4,'2026-01-02 03:04:05+00',$5,$6::timestamptz"
	c.exec(post, c.item, "100.1", state, nil, 2, nil)
	c.exec(post, c.item, "200.1", comment, c.owner, 1, "2026-01-02 03:05:00+00")
	// With updates off, a change that waits was never going to be posted.
	c.exec(post, c.item, "200.1", assignee, nil, 0, nil)
	old := func() string {
		t.Helper()
		var rows string
		if err := c.db.QueryRow(ctx, `SELECT coalesce(string_agg(row,E'\n' ORDER BY row),'') FROM (
 SELECT concat_ws(' ','link',o.provider,o.channel,o.thread,o.message,l.linked_by,l.linked_at AT TIME ZONE 'UTC',l.updates_by) AS row
 FROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id
 UNION ALL SELECT concat_ws(' ','post',o.thread,x.activity_id,x.shared_by,x.due_at AT TIME ZONE 'UTC',x.attempts,x.sent_at AT TIME ZONE 'UTC')
 FROM external_conversation_posts x JOIN external_conversation_objects o ON o.id=x.object_id) x`).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}
	c.exec("DELETE FROM external_conversation_posts WHERE activity_id=$1", assignee)
	want := old()
	c.exec(post, c.item, "200.1", assignee, nil, 0, nil)

	if err := migration.Run(ctx, c.db, false); err != nil {
		t.Fatal(err)
	}
	for sql, n := range map[string]int{
		"SELECT count(*) FROM discussion_channels WHERE kind='external' AND sync='off' AND workspace='' AND archived_at IS NULL":                2,
		"SELECT count(*) FROM discussion_channels WHERE (source,key) IN (('chatkind','C1'),('otherkind','C2'))":                                 2,
		"SELECT count(*) FROM item_discussion_links WHERE NOT synced":                                                                           3,
		"SELECT count(*) FROM item_discussion_links WHERE thread_key='300.1' AND message_key='300.5' AND linked_by='" + c.viewer.String() + "'": 1,
		"SELECT count(*) FROM item_subscriptions": 1,
		"SELECT count(*) FROM item_subscriptions WHERE thread_key='100.1' AND NOT comments AND stopped_at IS NULL AND subscribed_by='" + c.owner.String() + "'": 1,
		"SELECT count(*) FROM discussion_posts": 2,
		"SELECT count(*) FROM discussion_posts x JOIN item_subscriptions s ON s.id=x.subscription_id WHERE x.thread_key='100.1' AND x.attempts=2 AND x.sent_at IS NULL": 1,
		"SELECT count(*) FROM discussion_posts WHERE thread_key='200.1' AND subscription_id IS NULL AND sent_at IS NOT NULL AND shared_by='" + c.owner.String() + "'":   1,
		"SELECT count(*) FROM pg_class WHERE relname IN ('external_conversation_objects','item_external_conversation_links','external_conversation_posts')":             0,
		"SELECT count(*) FROM pg_proc WHERE proname='queue_external_conversation_post'":                                                                                 0,
	} {
		if got := c.count(sql); got != n {
			t.Errorf("%d, want %d: %s", got, n, sql)
		}
	}
	// What was linked reads as before: the thread with updates on, the others without, and the shared comment.
	links, err := c.as(c.owner).Links(ctx, "TST", c.item)
	if err != nil || len(links) != 2 {
		t.Fatalf("the links of the provider: %v %+v", err, links)
	}
	for _, one := range links {
		if one.Updates != (one.Thread == "100.1") || one.LinkedAt.UTC().Format("2006-01-02 15:04:05") != "2026-01-02 03:04:05" {
			t.Errorf("a moved link: %+v", one)
		}
	}
	c.change("state", "")
	if c.waiting() != 2 {
		t.Fatalf("a change waits for the moved subscription, got %d", c.waiting())
	}
	c.exec("DELETE FROM discussion_posts WHERE activity_id NOT IN ($1,$2)", state, comment)

	// The way down refuses while messages are stored, and then puts every row back.
	c.exec("INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at) SELECT id,'1','1','hello',now() FROM discussion_channels LIMIT 1")
	if err := back(before); err == nil || !strings.Contains(err.Error(), "messages of discussions are stored") {
		t.Fatalf("going back with stored messages: %v", err)
	}
	c.exec("DELETE FROM discussion_messages")
	if err := back(before); err != nil {
		t.Fatal(err)
	}
	if got := old(); got != want {
		t.Fatalf("the way down:\n%s\nwant:\n%s", got, want)
	}
	if err := migration.Run(ctx, c.db, false); err != nil {
		t.Fatal(err)
	}
}

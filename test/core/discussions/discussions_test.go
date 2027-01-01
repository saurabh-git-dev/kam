//go:build e2e

// Package discussions tests the Discussions page's addresses and an item's linked threads: only a member of a
// channel reads it, someone who manages discussions sees its name, settings and members and changes them, and
// nobody else learns that it is there.
package discussions

import (
	"context"
	"strconv"
	"testing"

	"kam/test/harness"
)

type channel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sync     string `json:"sync"`
	Member   bool   `json:"member"`
	Archived bool   `json:"archived"`
	Messages int    `json:"messages"`
	Members  int    `json:"members"`
}

type link struct {
	ID          int64   `json:"id"`
	Member      bool    `json:"member"`
	ChannelID   *string `json:"channelId"`
	ChannelName string  `json:"channelName"`
	Thread      string  `json:"thread"`
	Synced      bool    `json:"synced"`
}

func channels(t *testing.T, c *harness.Client) []channel {
	t.Helper()
	var answer struct {
		Channels []channel `json:"channels"`
	}
	c.Get(t, "/api/v1/discussions/channels").Want(200).JSON(&answer)
	return answer.Channels
}

func threads(t *testing.T, c *harness.Client, path string) int {
	t.Helper()
	var page struct {
		Items []struct {
			Messages []struct {
				Text string `json:"text"`
			} `json:"messages"`
		} `json:"items"`
	}
	c.Get(t, path).Want(200).JSON(&page)
	return len(page.Items)
}

func links(t *testing.T, c *harness.Client, path string) []link {
	t.Helper()
	var page struct {
		Items []link `json:"items"`
	}
	c.Get(t, path).Want(200).JSON(&page)
	return page.Items
}

func TestDiscussions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	ctx := context.Background()
	// A channel with its messages comes from the provider, which no address stands in for.
	var id, item string
	if err := env.DB.QueryRow(ctx, `WITH c AS (INSERT INTO discussion_channels(kind,source,key,name,sync) VALUES ('external','slack','C0PLANNING','planning','channel') RETURNING id),
 author AS (INSERT INTO discussion_people(source,workspace,key,name) VALUES ('slack','T1','U1','Sam Guest') RETURNING id),
 m AS (INSERT INTO discussion_messages(channel_id,key,thread_key,author_id,text,sent_at)
  SELECT c.id,x.key,'100.1',author.id,x.text,now() FROM c,author,(VALUES ('100.1','The deploy window moved'),('100.2','Fine with me')) x(key,text))
 SELECT id::text FROM c`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := env.DB.QueryRow(ctx, `INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT p.id,1,'Fix login',(SELECT s.id FROM project_states s WHERE s.project_id=p.id ORDER BY s.position LIMIT 1),(SELECT u.id FROM people u WHERE u.email='member@example.test')
 FROM projects p WHERE p.key=$1 RETURNING id::text`, harness.Project).Scan(&item); err != nil {
		t.Fatal(err)
	}
	var linked int64
	if err := env.DB.QueryRow(ctx, "INSERT INTO item_discussion_links(item_id,channel_id,thread_key) VALUES ($1,$2,'100.1') RETURNING id", item, id).Scan(&linked); err != nil {
		t.Fatal(err)
	}
	me := func(c *harness.Client) string {
		t.Helper()
		var answer struct {
			ID string `json:"id"`
		}
		c.Get(t, "/api/me").Want(200).JSON(&answer)
		return answer.ID
	}
	at := "/api/v1/discussions/channels/" + id
	// A file of the first message, stored, and one that was too large.
	var stored string
	if err := env.DB.QueryRow(ctx, `WITH f AS (INSERT INTO files(id,file_name,size_bytes,uploaded_by) SELECT gen_random_uuid(),'plan.pdf',13,p.id FROM people p WHERE p.id='00000000-0000-4000-8000-000000000003' RETURNING id),
 m AS (SELECT id FROM discussion_messages WHERE key='100.1'),
 kept AS (INSERT INTO discussion_message_files(message_id,key,name,size_bytes,media_type,file_id,due_at) SELECT m.id,'F1','plan.pdf',13,'application/pdf',f.id,NULL FROM m,f),
 large AS (INSERT INTO discussion_message_files(message_id,key,position,name,skipped,due_at) SELECT m.id,'F2',1,'huge.zip','too_large',NULL FROM m)
 SELECT id::text FROM f`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	file := at + "/files/" + stored
	sync := map[string]any{"sync": "thread"}

	t.Run("without a session nothing answers", func(t *testing.T) {
		anyone := env.NewClient("anyone")
		anyone.Get(t, "/api/v1/discussions/channels").Want(401)
		anyone.Get(t, at+"/messages").Want(401)
		anyone.Get(t, file).Want(401)
		anyone.Post(t, at+"/sync", sync).Want(401)
	})

	t.Run("someone who is not a member finds no channel, and the same answer as for none", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			if got := channels(t, c); len(got) != 0 {
				t.Errorf("%s lists %+v", c.Name, got)
			}
			for _, path := range []string{at, at + "/messages", at + "/threads/100.1", at + "/members", file} {
				c.Get(t, path).Want(404)
			}
			c.Get(t, "/api/v1/discussions/channels/00000000-0000-4000-8000-000000000000/messages").Want(404)
		}
	})

	t.Run("who manages discussions sees a channel they are not in, without its messages", func(t *testing.T) {
		got := channels(t, people.Admin)
		if len(got) != 1 || got[0].Name != "planning" || got[0].Member {
			t.Fatalf("the admin lists %+v", got)
		}
		var details channel
		people.Admin.Get(t, at).Want(200).JSON(&details)
		if details.Messages != 2 || details.Member {
			t.Errorf("the admin reads %+v", details)
		}
		if n := threads(t, people.Admin, at+"/messages"); n != 0 {
			t.Errorf("the admin reads %d threads of a channel they are not in", n)
		}
		people.Admin.Get(t, at+"/members").Want(200)
		people.Admin.Get(t, file).Want(404)
	})

	t.Run("only who manages discussions changes a channel or its members", func(t *testing.T) {
		add := map[string]any{"personId": me(people.Member)}
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Post(t, at+"/members", add).Want(403)
			c.Post(t, at+"/members/1/remove", nil).Want(403)
			c.Post(t, at+"/sync", sync).Want(403)
			c.Post(t, at+"/archive", nil).Want(403)
			c.Get(t, "/api/v1/discussions/places").Want(403)
			c.Post(t, "/api/v1/discussions/channels", map[string]any{"source": "slack", "key": "C0OTHER", "sync": "off"}).Want(403)
		}
		people.Admin.Post(t, at+"/members", add).Want(201)
	})

	t.Run("a person added in kam reads the channel", func(t *testing.T) {
		got := channels(t, people.Member)
		if len(got) != 1 || !got[0].Member {
			t.Fatalf("the member lists %+v", got)
		}
		if n := threads(t, people.Member, at+"/messages"); n != 1 {
			t.Errorf("the member reads %d threads", n)
		}
		var thread struct {
			Messages []struct {
				Text   string `json:"text"`
				Author struct {
					Name string `json:"name"`
				} `json:"author"`
			} `json:"messages"`
		}
		people.Member.Get(t, at+"/threads/100.1").Want(200).JSON(&thread)
		if len(thread.Messages) != 2 || thread.Messages[0].Author.Name != "Sam Guest" {
			t.Errorf("the thread reads %+v", thread)
		}
		var members struct {
			Items []struct {
				Name    string `json:"name"`
				AddedID *int64 `json:"addedId"`
				AddedBy string `json:"addedBy"`
			} `json:"items"`
		}
		people.Member.Get(t, at+"/members").Want(200).JSON(&members)
		if len(members.Items) != 1 || members.Items[0].Name != "Max Member" || members.Items[0].AddedID == nil || members.Items[0].AddedBy != "Ada Admin" {
			t.Fatalf("the members read %+v", members.Items)
		}
		people.Viewer.Get(t, at+"/messages").Want(404)
	})

	t.Run("a member reads the files of a message, and opens a stored one", func(t *testing.T) {
		var thread struct {
			Messages []struct {
				Files []struct {
					Name  string `json:"name"`
					State string `json:"state"`
					URL   string `json:"url"`
				} `json:"files"`
			} `json:"messages"`
		}
		people.Member.Get(t, at+"/threads/100.1").Want(200).JSON(&thread)
		got := thread.Messages[0].Files
		if len(got) != 2 || got[0].Name != "plan.pdf" || got[0].State != "stored" || got[0].URL != file || got[1].State != "too_large" || got[1].URL != "" || len(thread.Messages[1].Files) != 0 {
			t.Fatalf("the files read %+v", thread)
		}
		// This kam has no file storage, which only someone who may open the file learns.
		people.Member.Get(t, file).Want(503)
		people.Viewer.Get(t, file).Want(404)
		people.Member.Get(t, at+"/files/00000000-0000-4000-8000-000000000000").Want(404)
		people.Member.Get(t, at+"/files/plan.pdf").Want(404)
		people.Member.Get(t, "/api/v1/discussions/channels/00000000-0000-4000-8000-000000000000/files/"+stored).Want(404)
	})

	t.Run("an item's linked thread names its channel only for a member of it", func(t *testing.T) {
		list := "/api/v1/projects/" + harness.Project + "/items/" + item + "/discussion-links"
		mine := links(t, people.Member, list)
		if len(mine) != 1 || !mine[0].Member || mine[0].ChannelName != "planning" || mine[0].ChannelID == nil || mine[0].Thread != "100.1" {
			t.Fatalf("the member reads %+v", mine)
		}
		theirs := links(t, people.Viewer, list)
		if len(theirs) != 1 || theirs[0].Member || theirs[0].ChannelName != "" || theirs[0].ChannelID != nil || theirs[0].Thread != "" {
			t.Fatalf("the viewer, who is not in the channel, reads %+v", theirs)
		}
		if outside := links(t, people.Outsider, list); len(outside) != 0 {
			t.Fatalf("the outsider, who may not read the item, reads %+v", outside)
		}
		// The item's Discussions tab reads the same places, by the same rule.
		type place struct {
			Kind        string  `json:"kind"`
			Member      bool    `json:"member"`
			ChannelName string  `json:"channelName"`
			ChannelKey  string  `json:"channelKey"`
			ChannelID   *string `json:"channelId"`
			Thread      string  `json:"thread"`
			LinkID      *int64  `json:"linkId"`
			Messages    int64   `json:"messages"`
			Synced      bool    `json:"synced"`
			Sync        *string `json:"sync"`
		}
		places := func(c *harness.Client) []place {
			t.Helper()
			var answer struct {
				Places []place `json:"places"`
			}
			c.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+item+"/discussions").Want(200).JSON(&answer)
			return answer.Places
		}
		if got := places(people.Member); len(got) != 1 || got[0].Kind != "thread" || !got[0].Member || got[0].ChannelName != "planning" || got[0].ChannelKey != "C0PLANNING" ||
			got[0].Thread != "100.1" || got[0].LinkID == nil || *got[0].LinkID != linked || got[0].Messages != 2 || !got[0].Synced || got[0].Sync == nil || *got[0].Sync != "channel" {
			t.Fatalf("the member reads %+v", got)
		}
		if got := places(people.Viewer); len(got) != 1 || got[0].Member || got[0].ChannelName != "" || got[0].ChannelKey != "" || got[0].ChannelID != nil || got[0].Thread != "" || got[0].Messages != 0 || got[0].Synced || got[0].Sync != nil {
			t.Fatalf("the viewer, who is not in the channel, reads %+v", got)
		}
		people.Outsider.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+item+"/discussions").Want(404)
		env.NewClient("anyone").Get(t, "/api/v1/projects/"+harness.Project+"/items/"+item+"/discussions").Want(401)
		one := list + "/" + strconv.FormatInt(linked, 10)
		people.Outsider.Post(t, one+"/remove", nil).Want(404)
		people.Viewer.Post(t, one+"/remove", nil).Want(404)
		people.Member.Post(t, one+"/remove", nil).Want(204)
		people.Member.Post(t, one+"/remove", nil).Want(404)
	})

	t.Run("who manages discussions sets sync, archives, and cannot store a channel of a provider that is not connected", func(t *testing.T) {
		people.Admin.Post(t, at+"/sync", map[string]any{"sync": "thread", "keepDays": 7}).Want(422)
		people.Admin.Post(t, at+"/sync", map[string]any{"sync": "everything"}).Want(400, 422)
		people.Admin.Post(t, at+"/sync", map[string]any{"sync": "thread", "keepDays": 90}).Want(204)
		var details struct {
			channel
			KeepDays  *int `json:"keepDays"`
			KeepFiles bool `json:"keepFiles"`
		}
		people.Admin.Get(t, at).Want(200).JSON(&details)
		if details.Sync != "thread" || details.KeepDays == nil || *details.KeepDays != 90 || !details.KeepFiles {
			t.Errorf("the settings read %+v", details)
		}
		people.Admin.Post(t, at+"/sync", map[string]any{"sync": "thread", "keepFiles": false}).Want(204)
		people.Admin.Get(t, at).Want(200).JSON(&details)
		if details.KeepFiles {
			t.Error("the channel keeps no files from now on")
		}
		people.Admin.Post(t, at+"/sync", map[string]any{"sync": "channel"}).Want(409)
		people.Admin.Post(t, "/api/v1/discussions/channels", map[string]any{"source": "slack", "key": "C0OTHER", "sync": "off"}).Want(409)
		people.Admin.Post(t, at+"/archive", nil).Want(204)
		people.Admin.Get(t, at).Want(200).JSON(&details)
		if !details.Archived || details.Sync != "off" || details.Messages != 2 {
			t.Errorf("the archived channel reads %+v", details)
		}
		// Someone who may edit the item would bring the channel back from its linked thread, if the provider were connected.
		var again int64
		if err := env.DB.QueryRow(ctx, "INSERT INTO item_discussion_links(item_id,channel_id,thread_key) VALUES ($1,$2,'100.1') RETURNING id", item, id).Scan(&again); err != nil {
			t.Fatal(err)
		}
		restoring := "/api/v1/projects/" + harness.Project + "/items/" + item + "/discussions/restore"
		restore := map[string]any{"linkId": again}
		people.Member.Post(t, restoring, map[string]any{}).Want(422)
		people.Member.Post(t, restoring, map[string]any{"subscriptionId": 999999}).Want(404)
		people.Viewer.Post(t, restoring, restore).Want(404)
		people.Outsider.Post(t, restoring, restore).Want(404)
		people.Member.Post(t, restoring, restore).Want(409)
		// Its members go on reading what is stored.
		if n := threads(t, people.Member, at+"/messages"); n != 1 {
			t.Errorf("the member reads %d threads of the archived channel", n)
		}
		var places struct {
			Items []any `json:"items"`
		}
		people.Admin.Get(t, "/api/v1/discussions/places").Want(200).JSON(&places)
		if len(places.Items) != 0 {
			t.Errorf("no provider is connected, so there is no place to add: %+v", places.Items)
		}
		var members struct {
			Items []struct {
				AddedID *int64 `json:"addedId"`
			} `json:"items"`
		}
		people.Admin.Get(t, at+"/members").Want(200).JSON(&members)
		people.Admin.Post(t, at+"/members/"+strconv.FormatInt(*members.Items[0].AddedID, 10)+"/remove", nil).Want(204)
		people.Member.Get(t, at+"/messages").Want(404)
		people.Member.Get(t, file).Want(404)
	})
}

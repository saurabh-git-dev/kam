//go:build e2e

// Package webhooks tests webhooks both ways: those kam sends, through a receiver that holds them to Standard
// Webhooks, and those that code hosts and Slack send to kam.
package webhooks

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"kam/test/harness"
	"kam/test/harness/webhooks"
)

const wait = 10 * time.Second

func TestOutgoing(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	receiver := webhooks.NewReceiver(t)

	var hook struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	people.Admin.Post(t, "/api/v1/webhooks", map[string]any{"name": "E2E receiver", "url": receiver.URL, "events": []string{"item.created", "item.changed"},
		"projects": []string{harness.Project}, "enabled": true}).Want(201).JSON(&hook)
	receiver.Secret(t, hook.Secret)
	path := "/api/v1/webhooks/" + hook.ID

	ok := func(t *testing.T, call webhooks.Call) {
		t.Helper()
		for _, problem := range call.Problems {
			t.Error(problem)
		}
	}

	t.Run("a test call is signed", func(t *testing.T) {
		people.Admin.Post(t, path+"/test", nil).Want(204)
		call := receiver.Wait(t, wait)
		ok(t, call)
		if call.Event.Type != "test" {
			t.Errorf("type %q, want test", call.Event.Type)
		}
	})

	var state string
	var board struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	people.Member.Get(t, "/api/v1/projects/"+harness.Project+"/board").Want(200).JSON(&board)
	if len(board.States) == 0 {
		t.Fatal("the board has no states")
	}
	state = board.States[0].ID

	t.Run("a new item is item.created, with its key and project", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/projects/"+harness.Project+"/items", map[string]any{"title": "Hooked", "stateId": state}).Want(201)
		call := receiver.Wait(t, wait)
		ok(t, call)
		var data struct {
			Project struct{ Key string }
			Item    struct{ Key, Title, URL string }
			Actor   struct{ Name string }
		}
		_ = json.Unmarshal(call.Event.Data, &data)
		if call.Event.Type != "item.created" || data.Project.Key != harness.Project || data.Item.Title != "Hooked" || data.Item.URL == "" {
			t.Errorf("got %s %s", call.Event.Type, call.Body)
		}
	})

	t.Run("a failed call comes again with the same id and a new signature", func(t *testing.T) {
		receiver.AnswerNext(500)
		people.Member.Post(t, "/api/v1/projects/"+harness.Project+"/items", map[string]any{"title": "Again", "stateId": state}).Want(201)
		first := receiver.Wait(t, wait)
		ok(t, first)
		var deliveries struct {
			Items []struct {
				ID       string `json:"id"`
				Status   int    `json:"status"`
				Attempts int    `json:"attempts"`
				DueAt    *time.Time
			} `json:"items"`
		}
		// The receiver has the call a moment before kam has saved the answer.
		for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			people.Admin.Get(t, path+"/deliveries").Want(200).JSON(&deliveries)
			if len(deliveries.Items) > 0 && deliveries.Items[0].Status != 0 {
				break
			}
		}
		if len(deliveries.Items) == 0 || deliveries.Items[0].Status != 500 || deliveries.Items[0].DueAt == nil {
			t.Fatalf("the failed delivery isn't due again: %+v", deliveries.Items)
		}
		// The next try is a minute away. Bring it forward instead of waiting.
		if _, err := env.DB.Exec(context.Background(), "UPDATE webhook_deliveries SET due_at=now() WHERE id=$1", deliveries.Items[0].ID); err != nil {
			t.Fatal(err)
		}
		again := receiver.Wait(t, wait)
		ok(t, again)
		// Standard Webhooks, "Webhook metadata": the id is the same on every try, so a receiver can drop duplicates.
		if again.ID != first.ID {
			t.Errorf("the retry has id %q, the first try %q", again.ID, first.ID)
		}
		// kam notes the answer just after the receiver has it.
		for deadline := time.Now().Add(wait); ; time.Sleep(100 * time.Millisecond) {
			people.Admin.Get(t, path+"/deliveries").Want(200).JSON(&deliveries)
			if deliveries.Items[0].Status != 500 || time.Now().After(deadline) {
				break
			}
		}
		if got := deliveries.Items[0]; got.Status != 204 || got.Attempts != 2 || got.DueAt != nil {
			t.Errorf("after the retry the delivery is %+v", got)
		}
	})

	t.Run("410 Gone turns the webhook off", func(t *testing.T) {
		receiver.AnswerNext(410)
		people.Member.Post(t, "/api/v1/projects/"+harness.Project+"/items", map[string]any{"title": "Gone", "stateId": state}).Want(201)
		ok(t, receiver.Wait(t, wait))
		var list struct {
			Items []struct {
				ID      string `json:"id"`
				Enabled bool   `json:"enabled"`
				Stopped string `json:"stopped"`
			} `json:"items"`
		}
		deadline := time.Now().Add(wait)
		for {
			people.Admin.Get(t, "/api/v1/webhooks").Want(200).JSON(&list)
			if len(list.Items) == 1 && list.Items[0].Stopped == "gone" || time.Now().After(deadline) {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
		if len(list.Items) != 1 || list.Items[0].Enabled || list.Items[0].Stopped != "gone" {
			t.Errorf("after 410 the webhook is %+v, want stopped as gone", list.Items)
		}
	})

	t.Run("someone who can't manage integrations can't see webhooks", func(t *testing.T) {
		people.Member.Get(t, "/api/v1/webhooks").Want(403)
	})
}

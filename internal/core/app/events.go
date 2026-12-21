package app

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ProjectChannel struct{ Key string }

// PersonChannel carries what one person read or was notified of, so their open boards, items and inboxes follow.
func PersonChannel(person uuid.UUID) ProjectChannel {
	return ProjectChannel{Key: "person:" + person.String()}
}

type ProjectEvents struct {
	mu      sync.Mutex
	clients map[ProjectChannel]map[chan struct{}]struct{}
	// listening is set while this copy of kam hears changes from the database.
	listening bool
}

func NewProjectEvents() *ProjectEvents {
	return &ProjectEvents{clients: make(map[ProjectChannel]map[chan struct{}]struct{})}
}

func (events *ProjectEvents) Subscribe(project ProjectChannel) (chan struct{}, func()) {
	events.mu.Lock()
	defer events.mu.Unlock()
	clients := events.clients[project]
	if clients == nil {
		clients = make(map[chan struct{}]struct{})
		events.clients[project] = clients
	}
	changed := make(chan struct{}, 1)
	clients[changed] = struct{}{}
	return changed, func() {
		events.mu.Lock()
		defer events.mu.Unlock()
		delete(clients, changed)
		if len(clients) == 0 {
			delete(events.clients, project)
		}
	}
}

func (events *ProjectEvents) publish(project ProjectChannel) {
	events.mu.Lock()
	defer events.mu.Unlock()
	events.wake(project)
}

func (events *ProjectEvents) wake(project ProjectChannel) {
	for ch := range events.clients[project] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// listen records whether the database connection works. Changes may have been missed before it did, so everyone refreshes.
func (events *ProjectEvents) listen(ok bool) {
	events.mu.Lock()
	defer events.mu.Unlock()
	events.listening = ok
	if ok {
		for project := range events.clients {
			events.wake(project)
		}
	}
}

func (events *ProjectEvents) Hears() bool {
	events.mu.Lock()
	defer events.mu.Unlock()
	return events.listening
}

// StartLiveUpdates hears about changes to projects from the database until the context ends. The changes can come from
// any copy of kam, and from Slack, GitHub or background work. Call it before the jobs start and before Handler.
func (s *App) StartLiveUpdates(ctx context.Context) {
	s.Events = NewProjectEvents()
	if s.Keys == nil {
		s.Keys = NewKeyCache()
	}
	go func() {
		for ctx.Err() == nil {
			err := s.hearChanges(ctx)
			s.Events.listen(false)
			if ctx.Err() != nil {
				return
			}
			log.Printf("Live updates lost the database connection and will try again: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}()
}

func (s *App) hearChanges(ctx context.Context) error {
	pooled, err := s.DB.Acquire(ctx)
	if err != nil {
		return err
	}
	// This connection keeps listening, so it must never go back to the pool.
	conn := pooled.Hijack()
	defer conn.Close(context.WithoutCancel(ctx))
	if _, err := conn.Exec(ctx, "LISTEN key_changes"); err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, "LISTEN project_changes"); err != nil {
		return err
	}
	// Notices about keys may have been missed while nobody listened.
	s.Keys.Forget()
	s.Events.listen(true)
	for {
		wait, stop := context.WithTimeout(ctx, 30*time.Second)
		message, err := conn.WaitForNotification(wait)
		quiet := wait.Err() != nil && ctx.Err() == nil
		stop()
		if err == nil && message.Channel == "key_changes" {
			s.Keys.Forget()
			continue
		}
		if err == nil {
			// A copy of kam from when it had workspaces still names the workspace first, as default/KEY.
			key := message.Payload
			if _, after, ok := strings.Cut(key, "/"); ok {
				key = after
			}
			s.Events.publish(ProjectChannel{key})
			continue
		}
		if !quiet {
			return err
		}
		// A connection that broke without a word looks the same as a quiet one.
		check, stop := context.WithTimeout(ctx, 10*time.Second)
		err = conn.Ping(check)
		stop()
		if err != nil {
			return err
		}
	}
}

// Announce tells open boards in every copy of kam that a project changed.
func (s *App) Announce(ctx context.Context, project ProjectChannel) {
	listening := s.Events.Hears()
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if s.Shared().AnnounceProject(ctx, project.Key) != nil || !listening {
		s.Events.publish(project)
	}
}

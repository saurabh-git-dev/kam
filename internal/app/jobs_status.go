package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/core/app"
)

// Each kind of background work, as Settings → Background work names it.
const (
	workInbox            = "inbox"
	workWebhooks         = "webhooks"
	workFiles            = "files"
	workCleanup          = "cleanup"
	workReminders        = "reminders"
	workBackups          = "backups"
	workPersonal         = "personal reminders"
	workNotes            = "notes"
	workPilot            = "pilot"
	workDiscussion       = "posts to discussions"
	workDiscussionImport = "discussion import"
	workDiscussionFiles  = "discussion files"
	workDiscussionUpkeep = "discussion upkeep"
)

// done is written at most this often while work keeps going well, so a loop every few seconds does not write every time.
const (
	doneEvery   = time.Minute
	failedEvery = 10 * time.Second
)

type status struct {
	mu   sync.Mutex
	runs map[string]*run
}

type run struct {
	written  time.Time
	failing  bool
	failures int32
}

func newStatus() *status { return &status{runs: map[string]*run{}} }

type failure struct {
	doing string
	err   error
}

// failed returns the failure, or nil when err is nil or only says that kam is stopping.
func failed(doing string, err error) *failure {
	if err == nil || errors.Is(err, context.Canceled) {
		return nil
	}
	return &failure{doing, err}
}

// A nil failure means it went well.
func (s Jobs) saveRun(ctx context.Context, name string, f *failure) {
	if ctx.Err() != nil {
		return
	}
	s.status.mu.Lock()
	r := s.status.runs[name]
	if r == nil {
		r = &run{}
		s.status.runs[name] = r
	}
	now := time.Now()
	write := false
	if f == nil {
		write = r.failing || now.Sub(r.written) >= doneEvery
		r.failing, r.failures = false, 0
	} else {
		r.failures++
		write = !r.failing || now.Sub(r.written) >= failedEvery
		r.failing = true
	}
	failures := r.failures
	if write {
		r.written = now
	}
	s.status.mu.Unlock()
	if !write {
		return
	}
	save, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var err error
	if f == nil {
		err = s.Shared().SaveJobSuccess(save, name)
	} else {
		err = s.Shared().SaveJobFailure(save, shared.SaveJobFailureParams{Name: name, Failures: failures, Doing: f.doing, Error: app.ErrorText(f.err)})
	}
	if err != nil && ctx.Err() == nil {
		log.Printf("How background work went could not be saved: %v", err)
	}
}

---
name: add-job
description: How to add background work to kam, on the one schedule in internal/app. Use before adding a loop, a ticker or a goroutine that runs without a request.
---

# Add a job

1. **Queue the work in a table**, usually filled by a trigger or a request, and claim it in the round with
   `FOR UPDATE SKIP LOCKED`, so several kam processes can run together. Work that runs once per period claims the
   period in the database, as backups do.
2. **Write the round** in `internal/app/jobs_<work>.go`: `func (s Jobs) <work>Round(ctx context.Context)`, which does one
   round and returns. When it needs something made once, such as a client, write
   `func <work>Round(s Jobs) func(context.Context)` that makes it and returns the round. Return nil when the work is
   off in this kam.
3. **Add an entry** to `Schedule` in `internal/app/jobs_schedule.go`: a name, `First` (how long after the start; 0 is at
   once) and `Every`. Add it to `TestSchedule` too. Never start a goroutine or a ticker of your own.
4. **Report** problems with `s.note(ctx, work, failed(...))`, so Settings shows them under background work.
5. A job never calls a model by itself (see AGENTS.md). The one exception is a person's own saved Pilot reminder,
   which runs as its owner at the time they set, through `pilot.Service.Begin` like a chat. Never a run started per
   event or by someone else's action.
6. **A provider's work** is not in `Schedule`: the provider returns it from `provider.Scheduled.Jobs`, with its Plug
   (the core of each of its points), and `Plugged()` in `internal/app/jobs_providers.go` adds it after the schedule
   ([add-provider](../add-provider/SKILL.md)).
7. `go run ./cmd/kam jobs` prints the schedule.

package reminders

import "context"

// DiscardOld deletes runs older than 90 days and reminders removed more than 90 days ago, a batch at a time.
func (s Service) DiscardOld(ctx context.Context) error {
	for _, discard := range []func(context.Context) (int64, error){s.Queries.DiscardOldRuns, s.Queries.DiscardRemovedReminders} {
		for ctx.Err() == nil {
			count, err := discard(ctx)
			if err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}

package codehosts

import (
	"context"
	"sync"
	"time"

	"kam/internal/contracts/points/codehost"
)

// maxProgress is how many pull requests of one item are asked about. The rest show only their state.
const maxProgress = 20

// AddProgress asks the hosts how far the open pull requests among the links are: reviews and checks. It asks with the
// account of the person, a few at a time, and keeps nothing. reader gives that account at the host of a link, or nil.
// A pull request that the host does not answer for keeps no progress.
func AddProgress(ctx context.Context, links []DevelopmentLink, reader func(host string) codehost.Reviewed) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var mu sync.Mutex
	var wait sync.WaitGroup
	slots := make(chan struct{}, 4)
	asked := 0
	for i := range links {
		link := &links[i]
		if link.Kind != codehost.PullRequest || link.Ref != "" || link.Progress != nil || (link.State != "open" && link.State != "draft") || asked >= maxProgress {
			continue
		}
		one := reader(link.Host)
		if one == nil {
			continue
		}
		asked++
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			progress, err := one.Progress(ctx, codehost.Repository{ID: link.RepositoryID, Path: link.Repository}, link.Number)
			if err != nil || progress == (codehost.Progress{}) {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			link.Progress = &progress
		})
	}
	wait.Wait()
}

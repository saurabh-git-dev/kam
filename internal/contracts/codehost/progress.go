package codehost

import (
	"context"
	"errors"
)

// What reviewers said about a pull request, all together.
const (
	Approved         = "approved"
	ChangesRequested = "changes_requested"
	ReviewPending    = "pending"
)

// How the checks of the newest commit of a pull request went, all together.
const (
	ChecksRunning = "running"
	ChecksPassed  = "passed"
	ChecksFailed  = "failed"
)

// Progress is how far an open pull request is. Each part is empty when the host does not tell it to this account, or,
// for checks, when there are none.
type Progress struct {
	Review string `json:"review,omitempty" enum:"approved,changes_requested,pending"`
	Checks string `json:"checks,omitempty" enum:"running,passed,failed"`
}

// Reviewed tells the progress of a pull request, as one account sees it. It asks the host each time and keeps nothing.
type Reviewed interface {
	Progress(ctx context.Context, from Repository, number int64) (Progress, error)
}

// Verdict is what one reviewer said last.
type Verdict struct {
	Who   string
	State string // approved, changes_requested, or empty when the review does not count anymore
}

// ReviewOf puts the last word of each reviewer together. Anyone asking for changes outweighs an approval.
func ReviewOf(said []Verdict) string {
	last := map[string]string{}
	for _, one := range said {
		last[one.Who] = one.State
	}
	review := ReviewPending
	for _, state := range last {
		switch state {
		case ChangesRequested:
			return ChangesRequested
		case Approved:
			review = Approved
		}
	}
	return review
}

// ChecksOf puts the checks together: one failure fails all, and one that is still going keeps them running.
func ChecksOf(states []string) string {
	all := ""
	for _, one := range states {
		switch one {
		case ChecksFailed:
			return ChecksFailed
		case ChecksRunning:
			all = ChecksRunning
		case ChecksPassed:
			if all == "" {
				all = ChecksPassed
			}
		}
	}
	return all
}

// Optional leaves out a part that this account may not read.
func Optional(err error) error {
	if errors.Is(err, ErrHidden) {
		return nil
	}
	return err
}

// StatusOf reads the combined commit status of GitHub, Gitea and Forgejo.
func StatusOf(state string) string {
	switch state {
	case "success", "warning":
		return ChecksPassed
	case "failure", "error":
		return ChecksFailed
	case "pending":
		return ChecksRunning
	}
	return ""
}

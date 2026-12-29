package gitlab

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"kam/internal/contracts/points/codehost"
)

func (g gitlab) Progress(ctx context.Context, from codehost.Repository, number int64) (codehost.Progress, error) {
	iid := codehost.Signed(codehost.PullRequest, number)
	var merge struct {
		ProjectID      int64  `json:"project_id"`
		Number         int64  `json:"iid"`
		DetailedStatus string `json:"detailed_merge_status"`
		HeadPipeline   *struct {
			Status string
		} `json:"head_pipeline"`
	}
	if err := g.get(ctx, fmt.Sprintf("/projects/%d/merge_requests/%d", from.ID, iid), &merge); err != nil {
		return codehost.Progress{}, err
	}
	if merge.ProjectID != from.ID || merge.Number != iid {
		return codehost.Progress{}, errors.New("the host answered with another merge request")
	}
	progress := codehost.Progress{Review: codehost.ReviewPending}
	// On GitLab Free asking for changes does not block the merge, so only the state of the reviewer tells it.
	var reviewers []struct{ State string }
	if err := codehost.Optional(g.get(ctx, fmt.Sprintf("/projects/%d/merge_requests/%d/reviewers", from.ID, iid), &reviewers)); err != nil {
		return progress, err
	}
	approvedBy := 0
	for _, one := range reviewers {
		switch one.State {
		case "requested_changes":
			progress.Review = codehost.ChangesRequested
		case "approved":
			approvedBy++
		}
	}
	if merge.DetailedStatus == "requested_changes" {
		progress.Review = codehost.ChangesRequested
	}
	if progress.Review != codehost.ChangesRequested {
		var approvals struct {
			ApprovalsLeft int `json:"approvals_left"`
			ApprovedBy    []struct {
				User struct{ ID int64 }
			} `json:"approved_by"`
		}
		// Approvals are not shown to everyone who can read the merge request.
		if err := codehost.Optional(g.get(ctx, fmt.Sprintf("/projects/%d/merge_requests/%d/approvals", from.ID, iid), &approvals)); err != nil {
			return progress, err
		}
		if (len(approvals.ApprovedBy) > 0 || approvedBy > 0) && approvals.ApprovalsLeft == 0 {
			progress.Review = codehost.Approved
		}
	}
	// Without the right to see pipelines, GitLab leaves the pipeline out.
	if merge.HeadPipeline != nil {
		progress.Checks = pipelineOf(merge.HeadPipeline.Status)
	}
	return progress, nil
}

// pipelineOf reads the status of a pipeline of GitLab. A manual or scheduled job still has to run.
func pipelineOf(status string) string {
	switch strings.ToLower(status) {
	case "success":
		return codehost.ChecksPassed
	case "failed", "canceled", "canceling":
		return codehost.ChecksFailed
	case "created", "waiting_for_resource", "preparing", "pending", "running", "manual", "scheduled", "waiting_for_callback":
		return codehost.ChecksRunning
	}
	return ""
}

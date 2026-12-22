package settings

import (
	"time"

	"kam/internal/libs/githubreleases"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

// ShowReleases answers from memory, and asks GitHub first only when nothing is known yet, the answer is old, or the
// request says refetch.
func (s Handlers) ShowReleases(c *gin.Context) {
	ctx := c.Request.Context()
	if c.Query("refetch") == "true" {
		c.JSON(200, s.releasesAnswer(s.Releases.Check(ctx)))
		return
	}
	c.JSON(200, s.releasesAnswer(s.Releases.State(ctx)))
}

type ReleasesQuery struct {
	Refetch bool `json:"refetch,omitempty" doc:"Ask GitHub again, whatever is kept. Not honoured when the server switched the check off"`
}

func (s Handlers) releasesAnswer(state ReleaseState) ReleasesAnswer {
	answer := ReleasesAnswer{Running: product.Version, IsRelease: githubreleases.IsVersion(product.Version), On: !s.Releases.Off, Failure: state.Failure, FailureText: releaseFailures[state.Failure]}
	if !state.CheckedAt.IsZero() {
		answer.CheckedAt = &state.CheckedAt
	}
	if latest := state.Latest; latest != nil {
		answer.Latest = &Release{Version: latest.Version, URL: latest.URL}
		if !latest.Published.IsZero() {
			answer.Latest.PublishedAt = &latest.Published
		}
		answer.Newer, _ = githubreleases.Newer(product.Version, latest.Version)
	}
	return answer
}

type ReleasesAnswer struct {
	Running   string `json:"running" doc:"The version this server runs, or dev for a build that is not a release"`
	IsRelease bool   `json:"isRelease" doc:"False for a build that is not a release, which cannot be compared"`
	On        bool   `json:"on" doc:"False when the server's KAM_RELEASE_CHECK=off keeps it from asking GitHub"`
	Newer     bool   `json:"newer" doc:"A newer release than the running one exists"`
	// Latest is the newest release that may be offered, kept when a later check fails.
	Latest      *Release   `json:"latest,omitempty"`
	CheckedAt   *time.Time `json:"checkedAt,omitempty"`
	Failure     string     `json:"failure,omitempty" enum:"unreachable,rate-limited,no-release,bad-answer" doc:"Why the last check failed"`
	FailureText string     `json:"failureText,omitempty" doc:"The failure in plain words"`
}

type Release struct {
	Version     string     `json:"version"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	URL         string     `json:"url" format:"uri"`
}

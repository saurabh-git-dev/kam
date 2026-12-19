//go:build e2e

package harness

import (
	"regexp"
	"strings"
)

// known are findings of the checkers that are reported on ATL-234 and not fixed yet. A suite logs them instead of
// failing, so the run stays useful while they wait. Each matches a problem by two parts of its text and says what is
// wrong; remove it with the fix, which comes in its own commit, never with a restructuring one.
var known = []struct{ where, what, why string }{}

// knownFinding is the reason a problem is known, or "".
func knownFinding(problem string) string {
	for _, one := range known {
		where := strings.Contains(problem, one.where)
		if strings.HasPrefix(one.where, "^") {
			where = regexp.MustCompile(one.where).MatchString(problem)
		}
		if where && strings.Contains(problem, one.what) {
			return one.why
		}
	}
	return ""
}

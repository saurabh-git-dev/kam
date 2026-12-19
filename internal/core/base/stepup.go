package base

import "github.com/gin-gonic/gin"

// RecentProof lets in a session that signed in, or confirmed that it is the person, within access.StepUpWindow. Otherwise it
// answers 403 with prove, and the web app asks to confirm. Anyone at an unlocked computer could otherwise add their own
// way into the account.
func (s Controller) RecentProof(c *gin.Context) bool {
	ok, err := s.StepUp.Recent(c.Request.Context(), Me(c).GrantID)
	switch {
	case err != nil:
		Problem(c, Internal, "")
	case !ok:
		Problem(c, Forbidden, "Confirm first that it is you.", Extra{"prove": true})
	}
	return err == nil && ok
}

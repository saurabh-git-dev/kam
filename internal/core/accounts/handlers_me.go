package accounts

import (
	"cmp"

	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) ShowMe(c *gin.Context) {
	p := base.Me(c)
	about, err := s.Queries.InstanceAbout(c.Request.Context())
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	signOutAt := ""
	if from, err := s.Queries.GrantSignOut(c.Request.Context(), p.GrantID); err == nil && s.Service.SignOutAddress(c.Request.Context(), from.ID, nil) != "" {
		signOutAt = from.Name
	}
	timeZone, _ := s.Queries.MyTimeZone(c.Request.Context(), p.ID)
	onboarding := ""
	if access.Covers(p.Permissions, []string{access.Everything}) {
		onboarding = about.Onboarding
	}
	c.JSON(200, ShowMeAnswer{Onboarding: onboarding, TimeZone: timeZone, ID: p.ID, Name: p.Name, Email: p.Email, Role: p.Role, Permissions: p.Permissions, Instance: cmp.Or(about.Name, product.Name), MustLink: p.MustLink, SignOutAt: signOutAt})
}

type ShowMeAnswer struct {
	Instance string    `json:"instance"`
	Email    string    `json:"email"`
	ID       uuid.UUID `json:"id"`
	MustLink bool      `json:"mustLink"`
	Name     string    `json:"name"`
	// Onboarding is the step that setting up a new kam is at, only for Root: done once it is over.
	Onboarding  string   `json:"onboarding,omitempty"`
	Permissions []string `json:"permissions"`
	Role        string   `json:"role"`
	SignOutAt   string   `json:"signOutAt"`
	// TimeZone is empty until it is chosen, or filled in from the browser.
	TimeZone string `json:"timeZone"`
}

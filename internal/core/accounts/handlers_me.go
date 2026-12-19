package accounts

import (
	"cmp"

	"kam/internal/core/base"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) ShowMe(c *gin.Context) {
	p := base.Me(c)
	name, err := s.Shared().InstanceName(c.Request.Context())
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	// The provider that signing out may sign out at as well.
	signOutAt := ""
	if from, err := s.Queries.GrantSignOut(c.Request.Context(), p.GrantID); err == nil && s.Service.SignOutAddress(c.Request.Context(), from.ID, nil) != "" {
		signOutAt = from.Name
	}
	// Empty until it is chosen, or filled in from the browser.
	timeZone, _ := s.Queries.MyTimeZone(c.Request.Context(), p.ID)
	c.JSON(200, ShowMeAnswer{TimeZone: timeZone, ID: p.ID, Name: p.Name, Email: p.Email, Role: p.Role, Permissions: p.Permissions, Instance: cmp.Or(name, product.Name), MustLink: p.MustLink, SignOutAt: signOutAt})
}

// ShowMeAnswer is the person signed in, what they may do, and the name of this kam.
type ShowMeAnswer struct {
	Instance    string    `json:"instance"`
	Email       string    `json:"email"`
	ID          uuid.UUID `json:"id"`
	MustLink    bool      `json:"mustLink"`
	Name        string    `json:"name"`
	Permissions []string  `json:"permissions"`
	Role        string    `json:"role"`
	// SignOutAt names the provider that signing out may sign out at as well.
	SignOutAt string `json:"signOutAt"`
	// TimeZone is empty until it is chosen, or filled in from the browser.
	TimeZone string `json:"timeZone"`
}

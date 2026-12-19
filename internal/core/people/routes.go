package people

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/people/queries"
	"kam/internal/core/spec"
)

// Routes are the people of this kam and their roles, below /api/settings.
func (s Handlers) Routes(api *spec.Group) {
	// The web app's client has these under settings, as before they had a folder of their own.
	api = api.In("settings")
	api.GET("/roles", s.ListRoles).Returns(200, base.Page[queries.RolesRow]{})
	people := api.Group("/people", middleware.Need("people.manage"))
	people.GET("", s.ListPeople).Returns(200, base.Page[ListedPerson]{})
	people.POST("", s.AddPerson).Reads(base.PersonInput{}).Returns(201, PasswordLinkAnswer{}).Problems(400, 409)
	people.POST("/:person", s.ChangePerson).Reads(base.PersonInput{}).Returns(204, nil).Problems(400, 404, 409)
	people.POST("/:person/password-link", s.PersonPasswordLink).Returns(200, PasswordLinkAnswer{}).Problems(404, 409)
	people.POST("/:person/password-allowed", s.AllowPassword).Reads(AllowPasswordInput{}).Returns(204, nil).Problems(400, 404, 409)
	people.POST("/:person/sign-out", s.SignOutPerson).Returns(204, nil).Problems(404, 409)
	people.GET("/:person/sessions", s.PersonSessions).Returns(200, base.Page[accounts.Session]{}).Problems(404)
	people.POST("/:person/sessions/:session/remove", s.EndPersonSession).Returns(204, nil).Problems(404, 409)
	people.POST("/:person/two-step-off", s.ResetTwoStep).Returns(204, nil).Problems(404, 409)
	people.POST("/:person/providers/:provider/remove", s.UnlinkPersonProvider).Returns(204, nil).Problems(404, 409)
	people.POST("/:person/role", s.SetPersonRole).Reads(SetPersonRoleInput{}).Returns(204, nil).Problems(400, 404, 409)
	people.POST("/:person/deactivate", s.DeactivatePerson).Reads(DeactivatePersonInput{}).Returns(200, DeactivatePersonAnswer{}).Problems(400, 404, 409)
	people.POST("/:person/activate", s.ActivatePerson).Returns(204, nil).Problems(404, 409)
	people.POST("/:person/delete", middleware.Need("people.delete"), s.DeletePerson).Returns(204, nil).Problems(404, 409)
	people.POST("/:person/anonymize", middleware.Need("people.delete"), s.AnonymizePerson).Returns(204, nil).Problems(404, 409)
	roles := api.Group("/roles", middleware.Need("roles.manage"))
	roles.POST("", s.SaveRole).Reads(SaveRoleInput{}).Returns(200, SaveRoleAnswer{}).Problems(400, 409)
	roles.POST("/remove", s.RemoveRole).Reads(RemoveRoleInput{}).Returns(204, nil).Problems(400, 409)
}

// MarkedRoutes are the accounts that people marked, as anyone sees them.
func (s Handlers) MarkedRoutes(scoped *spec.Group) {
	scoped.In("settings").GET("/marked-accounts", s.MarkedAccounts).Returns(200, base.Page[queries.MarkedAccountsRow]{})
}

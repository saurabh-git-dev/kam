package base

import (
	"kam/internal/core/app"

	"github.com/gin-gonic/gin"
)

// What the middleware puts on a request for the controllers. Only these helpers read or write them.
const personKey = "person"

// Me is the person who is signed in. Only routes behind RequireSession call it.
func Me(c *gin.Context) app.Person {
	return c.MustGet(personKey).(app.Person)
}

// SetPerson says who is signed in, for Me.
func SetPerson(c *gin.Context, person app.Person) {
	c.Set(personKey, person)
}

package provider

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Addressed is a provider with addresses of its own: its settings, a person's own account, what it shows of one work
// item, and the webhook that its vendor calls. Each is declared as the routes of kam are, so the API description
// shows them.
type Addressed interface {
	// Hooks adds the addresses that the vendor itself calls, below /api/webhooks. Every request is proven by its
	// signature, in the handler.
	Hooks(p *Plug, hooks Routes, web Web)
	// Routes adds the addresses for people.
	Routes(p *Plug, at Addresses)
	// ItemRoutes adds the addresses about one work item, below /api/v1/projects/:key/items/:item, for anyone signed
	// in. They have the middleware of every project route: a write shows on open boards, and an archived project takes
	// none. What the person may do with the item, each handler asks of its point's core.
	ItemRoutes(p *Plug, item Routes, web Web)
}

// Addresses are the groups that a provider adds its routes for people to.
type Addresses struct {
	// Settings is /api/v1/integrations/<kind>, for who may manage integrations.
	Settings Routes
	// Personal is /api/v1/integrations/<kind>/account, for anyone signed in, about their own account.
	Personal Routes
	Web      Web
}

// Routes registers routes and declares them at the same time. A handler is a method, whose name names the operation.
type Routes interface {
	Group(path string) Routes
	GET(path string, handler gin.HandlerFunc) Route
	POST(path string, handler gin.HandlerFunc) Route
}

// Route declares what a route reads and answers: a value of the Go type for a body, nil for none.
type Route interface {
	Says(summary string) Route
	Reads(body any) Route
	ReadsRaw(contentType string) Route
	Query(query any) Route
	Returns(status int, answer any) Route
	// Raw answers a body of this content type that no Go type describes.
	Raw(status int, contentType string) Route
	Redirects(status int) Route
	Problems(statuses ...int) Route
	// Named names the operation, for a handler whose name does not say it.
	Named(name string) Route
}

// Web is how a provider's handlers read a request and answer, as every controller of kam does.
type Web interface {
	// Me is the person who is signed in, on a route for people.
	Me(c *gin.Context) Person
	// Problem answers with the problem of a status and stops the request. An empty detail says the kind's own.
	Problem(c *gin.Context, status int, detail string)
	// Read reads a JSON body of at most limit bytes and gives what is wrong with its fields by their tags. It answers by
	// itself, with ok false, only for a body it cannot read.
	Read(c *gin.Context, v any, limit int64) (problems []FieldError, ok bool)
	// Refuse answers 422 with every wrong field, and says whether it did.
	Refuse(c *gin.Context, problems ...FieldError) bool
	// Checked holds a body that is read already to the limits its fields declare, and answers 422 when one is wrong.
	Checked(c *gin.Context, v any) bool
	// LinkState adds to a new state where linking a personal account started; LinkReturn is the page that linking
	// comes back to: the integration's own page, or the person's accounts.
	LinkState(state, from string) string
	LinkReturn(state, page string) string
}

// Person is who is signed in.
type Person struct {
	ID uuid.UUID
}

// FieldError says what is wrong with one field. Pointer is a JSON Pointer into the request body, such as "#/title".
type FieldError struct {
	Pointer, Detail string
}

// LinkInput says where linking a personal account started.
type LinkInput struct {
	From string `json:"from,omitempty" enum:"accounts,integration"`
}

// AuthorizeAnswer is the page of another service where the caller approves a sign-in, a link or an install.
type AuthorizeAnswer struct {
	AuthorizeURL string `json:"authorizeURL" format:"uri"`
}

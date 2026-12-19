package base

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"kam/internal/contracts/provider"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ItemScope is the work item an address names, and who asks for it.
type ItemScope struct {
	Actor  uuid.UUID `json:"actor"`
	Key    string    `json:"key"`
	ItemID uuid.UUID `json:"itemId"`
}

func DetailScope(c *gin.Context) (ItemScope, bool) {
	person := Me(c)
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		Problem(c, BadRequest, "")
		return ItemScope{}, false
	}
	return ItemScope{Key: c.Param("key"), ItemID: id, Actor: person.ID}, true
}

// The pages that another service sends people back to (ATL-237). Each integration comes back to its own page, and
// linking a personal account to the page it started on.
const (
	SlackPath    = "/settings/integrations/slack"
	AccountsPath = "/settings/accounts"
)

// fromIntegration marks the state of a personal link that started on an integration's own page. The state comes back
// from the other service, and a changed one is no longer found, so it can only choose between these two pages.
const fromIntegration = "~i"

// LinkState adds to a new state where linking started.
func LinkState(state, from string) string {
	if from == "integration" {
		return state + fromIntegration
	}
	return state
}

// LinkReturn is the page that linking comes back to: the integration's page, or the person's accounts.
func LinkReturn(state, integration string) string {
	if strings.HasSuffix(state, fromIntegration) {
		return integration
	}
	return AccountsPath
}

// LinkInput says where linking a personal account started. Providers read it too.
type LinkInput = provider.LinkInput

func SettingsID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		Problem(c, NotFound, "")
		return id, false
	}
	return id, true
}

// BindText reads bodies that carry a description or a comment, which are longer than other forms.
func BindText(c *gin.Context, v any) bool {
	return BindUpTo(c, v, 65536)
}

func Bind(c *gin.Context, v any) bool {
	return BindUpTo(c, v, 4096)
}

// BindUpTo reads a JSON body of at most this many bytes, and holds it to the limits its fields declare. It answers
// 413 for a longer body, 422 with a pointer for a field of the wrong type or out of its limits, and 400 for the rest.
func BindUpTo(c *gin.Context, v any, bytes int64) bool {
	problems, ok := Read(c, v, bytes)
	return ok && !Refuse(c, problems...)
}

// Read reads a JSON body of at most this many bytes and gives what is wrong with its fields by their tags, without
// answering, so that the handler can add the rules of its own and answer every wrong field at once with Refuse:
//
//	problems, ok := base.Read(c, &input, 4096)
//	if !ok {
//		return
//	}
//	if input.End < input.Start {
//		problems = append(problems, base.FieldError{Pointer: "#/end", Detail: "End after the start."})
//	}
//	if base.Refuse(c, problems...) {
//		return
//	}
//
// It answers by itself, and gives ok false, only for a body it cannot read: too large (413), a field of the wrong
// type (422), or not JSON (400).
func Read(c *gin.Context, v any, bytes int64) ([]FieldError, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bytes)
	if err := c.ShouldBindJSON(v); err != nil {
		bindProblem(c, err)
		return nil, false
	}
	return CheckBody(v), true
}

// Refuse answers 422 with every wrong field, the first problem for each pointer, and says whether it did. With one
// wrong field its sentence is also the detail, which is what people see.
func Refuse(c *gin.Context, problems ...FieldError) bool {
	if len(problems) == 0 {
		return false
	}
	seen := map[string]bool{}
	var once []FieldError
	for _, one := range problems {
		if !seen[one.Pointer] {
			seen[one.Pointer] = true
			once = append(once, one)
		}
	}
	detail := ""
	if len(once) == 1 {
		detail = once[0].Detail
	}
	Fields(c, detail, once...)
	return true
}

// Checked holds a body that is already read to the limits its fields declare (see check.go), and answers 422 with
// each field that is wrong.
func Checked(c *gin.Context, v any) bool {
	return !Refuse(c, CheckBody(v)...)
}

// bindProblem says what was wrong with a body: a field of the wrong type (422 with its JSON Pointer), a body that is
// too large, or one that could not be read at all.
func bindProblem(c *gin.Context, err error) {
	var wrongType *json.UnmarshalTypeError
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		Problem(c, TooLarge, "That is too long. Make it shorter and try again.")
	case errors.As(err, &wrongType) && wrongType.Field != "":
		pointer := "#/" + strings.ReplaceAll(wrongType.Field, ".", "/")
		Fields(c, "", FieldError{Pointer: pointer, Detail: "This must be " + jsonKind(wrongType.Type) + "."})
	default:
		Problem(c, BadRequest, "")
	}
}

func jsonKind(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Bool:
		return "true or false"
	case reflect.String:
		return "text"
	case reflect.Slice, reflect.Array:
		return "a list"
	case reflect.Map, reflect.Struct:
		return "an object"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16,
		reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return "a number"
	}
	return "a different kind of value"
}

// AuthorizeAnswer is the page of another service where the caller approves a sign-in, a link or an install. Providers
// answer it too.
type AuthorizeAnswer = provider.AuthorizeAnswer

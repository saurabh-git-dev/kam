package base

import (
	"net/mail"
	"regexp"
	"strings"

	"kam/internal/platform/support"
)

var usernameFormat = regexp.MustCompile("^[a-z0-9][a-z0-9._-]{1,39}$")

const usernameRule = "Use 2 to 40 letters, numbers, dots, dashes or underscores for the username."

// PersonInput is a person as root adds or changes them.
type PersonInput struct {
	Name     string `json:"name" check:"required,max=120"`
	Email    string `json:"email" check:"required,max=4000"`
	Username string `json:"username,omitempty" check:"max=4000" doc:"2 to 40 letters, numbers, dots, dashes or underscores."`
	Role     string `json:"role,omitempty" check:"max=4000"`
}

// Problems tidies the person as typed, and gives what is wrong with each field.
func (p *PersonInput) Problems() []FieldError {
	p.Name, p.Email, p.Username = strings.TrimSpace(p.Name), strings.ToLower(strings.TrimSpace(p.Email)), strings.ToLower(strings.TrimSpace(p.Username))
	var problems []FieldError
	if !support.ValidName(p.Name) {
		problems = append(problems, FieldError{Pointer: "#/name", Detail: "Enter a name."})
	}
	if address, err := mail.ParseAddress(p.Email); err != nil || address.Address != p.Email {
		problems = append(problems, FieldError{Pointer: "#/email", Detail: "Enter a valid email address."})
	}
	if p.Username != "" && !usernameFormat.MatchString(p.Username) {
		problems = append(problems, FieldError{Pointer: "#/username", Detail: usernameRule})
	}
	return problems
}

package app

import "github.com/google/uuid"

// Person is who is signed in, and how: through which grant, with which app and what it may do.
type Person struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	Name        string    `json:"name"`
	Role        string    `json:"role"`
	Permissions []string  `json:"permissions"`
	GrantID     uuid.UUID `json:"grantId"`
	Web         bool      `json:"web"`
	OnlyMcp     bool      `json:"onlyMcp"`
	App         string    `json:"app"`
	Rights      []string  `json:"rights"`
	Stopped     bool      `json:"stopped"`
	MustLink    bool      `json:"mustLink"`
}

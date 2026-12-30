package base

import (
	"errors"
	"log"

	"kam/internal/core/app"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func ItemError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		Problem(c, NotFound, "")
		return
	}
	if errors.Is(err, app.ErrUnreadable) {
		Problem(c, Conflict, err.Error())
		return
	}
	Problem(c, Internal, "")
}

func SettingsRefusal(c *gin.Context, message string) { Problem(c, BadRequest, message) }

func SettingsError(c *gin.Context, err error) {
	var refusal support.Refusal
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &refusal):
		Problem(c, Conflict, string(refusal))
	case errors.As(err, &pg) && pg.Code == "23505":
		Problem(c, Conflict, "Something with that name or address exists already.")
	case errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "23514"):
		Problem(c, BadRequest, "One of the values is not valid. Reload and try again.")
	case errors.Is(err, pgx.ErrNoRows):
		Problem(c, NotFound, "That does not exist any more. Reload and try again.")
	default:
		log.Printf("Settings: %v", err)
		Problem(c, Internal, product.Name+" could not save that. Try again.")
	}
}

func PlanningError(c *gin.Context, err error) {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			Problem(c, Conflict, "")
			return
		case "23503", "23514":
			Problem(c, BadRequest, "")
			return
		}
	}
	ItemError(c, err)
}

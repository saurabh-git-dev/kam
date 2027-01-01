package imports

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/base"
	"kam/internal/core/imports/queries"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service}
}

const mostFile = 20 << 20

func (s Handlers) ListImports(c *gin.Context) {
	ctx := c.Request.Context()
	me := base.Me(c).ID
	runs, err := s.Queries.ImportRuns(ctx, queries.ImportRunsParams{Key: c.Param("key"), Actor: me})
	if err != nil {
		log.Printf("Imports of %s: %v", c.Param("key"), err)
		base.Problem(c, base.Internal, product.Name+" could not read the imports. Try again.")
		return
	}
	states := []queries.ImportStatesRow{}
	project, err := s.Queries.ImportProject(ctx, queries.ImportProjectParams{Key: c.Param("key"), Actor: me})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if len(runs) == 0 {
			base.Problem(c, base.NotFound, "Only people who manage this project can import into it, and not while it is archived.")
			return
		}
	case err != nil:
		log.Printf("Imports of %s: %v", c.Param("key"), err)
		base.Problem(c, base.Internal, product.Name+" could not read the imports. Try again.")
		return
	default:
		if states, err = s.Queries.ImportStates(ctx, queries.ImportStatesParams{ProjectID: project.ID, Actor: me}); err != nil {
			log.Printf("Imports of %s: %v", c.Param("key"), err)
			base.Problem(c, base.Internal, product.Name+" could not read the imports. Try again.")
			return
		}
	}
	shown := make([]importRun, 0, len(runs))
	for _, r := range runs {
		shown = append(shown, importRun{r, raw(r.Statuses, "[]"), raw(r.Mapping, "null"), raw(r.Skipped, "[]"), raw(r.Columns, "null"), raw(r.Inputs, "{}")})
	}
	c.JSON(200, ListImportsAnswer{Runs: shown, States: states, CanImport: err == nil})
}

type importRun struct {
	queries.ImportRunsRow
	Statuses json.RawMessage `json:"statuses"`
	Mapping  json.RawMessage `json:"mapping"`
	Skipped  json.RawMessage `json:"skipped"`
	Columns  json.RawMessage `json:"columns"`
	Inputs   json.RawMessage `json:"inputs"`
}

func raw(value []byte, empty string) json.RawMessage {
	if len(value) == 0 || string(value) == "null" {
		return json.RawMessage(empty)
	}
	return value
}

// StartImport reads what the admin typed, or the file, and starts the import in the background. The token is used
// by this process for this run only; it is not stored or logged.
func (s Handlers) StartImport(c *gin.Context) {
	var input Request
	if strings.HasPrefix(c.ContentType(), "multipart/") {
		const tooBig = "Choose a file of at most 20 MB."
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, mostFile+1<<20)
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			base.Problem(c, base.BadRequest, tooBig)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, mostFile+1))
		if err != nil || len(data) > mostFile {
			base.Problem(c, base.BadRequest, tooBig)
			return
		}
		kind, found := importer.ForFile(header.Filename, data)
		if !found {
			base.Problem(c, base.BadRequest, product.Name+" cannot read this kind of file.")
			return
		}
		input = Request{Source: kind, FileName: header.Filename, File: data,
			OnlyOpen: c.PostForm("onlyOpen") == "true", NoComments: c.PostForm("noComments") == "true", Archived: c.PostForm("archived") == "true"}
	} else if !base.BindUpTo(c, &input, 65536) {
		return
	}
	source, err := Open(input)
	if err != nil {
		base.Problem(c, base.BadRequest, err.Error())
		return
	}
	id, err := s.Service.Begin(c.Request.Context(), c.Param("key"), base.Me(c).ID, source, input.Remembered(), nil)
	switch {
	case errors.Is(err, ErrNotAllowed):
		base.Problem(c, base.NotFound, "Only people who manage this project can import into it, and not while it is archived.")
	case errors.Is(err, ErrRunning):
		base.Problem(c, base.Conflict, "An import into this project is still running. Wait for it, or stop it first.")
	case err != nil:
		log.Printf("Import into %s could not start: %v", c.Param("key"), err)
		base.Problem(c, base.Internal, "The import could not start. Try again.")
	default:
		c.JSON(202, StartImportAnswer{ID: id})
	}
}

func (s Handlers) ConfirmImport(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.BadRequest, "Reload the page and try again.")
		return
	}
	var input ConfirmImportInput
	if !base.BindUpTo(c, &input, 65536) {
		return
	}
	mapping, _ := json.Marshal(input.Mapping)
	changed, err := s.Queries.ConfirmImport(c.Request.Context(), queries.ConfirmImportParams{ID: id, Mapping: mapping,
		Key: c.Param("key"), Actor: base.Me(c).ID})
	if err != nil {
		log.Printf("Import %s could not go on: %v", id, err)
		base.Problem(c, base.Internal, product.Name+" could not save the statuses. Try again.")
		return
	}
	if changed == 0 {
		base.Problem(c, base.Conflict, "This import is not waiting for statuses any more, or a status was removed. Reload the page.")
		return
	}
	c.Status(204)
}

func (s Handlers) StopImport(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	changed, err := s.Queries.StopImport(c.Request.Context(), queries.StopImportParams{ID: id, Key: c.Param("key"), Actor: base.Me(c).ID})
	if err != nil {
		log.Printf("Import %s could not stop: %v", id, err)
		base.Problem(c, base.Internal, product.Name+" could not stop the import. Try again.")
		return
	}
	if changed == 0 {
		base.Problem(c, base.Conflict, "This import has already ended. Reload the page.")
		return
	}
	c.Status(204)
}

type ConfirmImportInput struct {
	// Mapping gives the state for each status. 1600 is more than the 64 KB body holds.
	Mapping map[string]uuid.UUID `json:"mapping" check:"max=1600"`
}

type ListImportsAnswer struct {
	Runs      []importRun               `json:"runs"`
	States    []queries.ImportStatesRow `json:"states"`
	CanImport bool                      `json:"canImport"`
}

type StartImportAnswer struct {
	ID uuid.UUID `json:"id"`
}

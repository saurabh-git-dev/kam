package imports

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/base"
	"kam/internal/core/imports/queries"
	"kam/internal/core/pilot"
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
	members := []Member{}
	if len(runs) > 0 && runs[0].Phase == "mapping" && err == nil {
		if members, err = s.Service.members(ctx, project.ID, me); err != nil {
			log.Printf("Imports of %s: %v", c.Param("key"), err)
			base.Problem(c, base.Internal, product.Name+" could not read the imports. Try again.")
			return
		}
	}
	shown := make([]importRun, 0, len(runs))
	for _, r := range runs {
		shown = append(shown, importRun{r, r.Preview, r.Mapping, r.Skipped, r.Inputs})
	}
	c.JSON(200, ListImportsAnswer{Runs: shown, States: states, Members: members, CanImport: err == nil})
}

type importRun struct {
	queries.ImportRunsRow
	// Preview is null until the source was read.
	Preview base.Raw[Preview] `json:"preview" nullable:"true"`
	// Mapping is what was chosen so far while the import waits, else null.
	Mapping base.Raw[Choices]         `json:"mapping" nullable:"true"`
	Skipped base.Raw[[]importer.Skip] `json:"skipped"`
	Inputs  base.Raw[Inputs]          `json:"inputs"`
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

// SaveChoices keeps what the admin chose so far. The run goes on waiting, with a new preview when the columns changed.
func (s Handlers) SaveChoices(c *gin.Context) { s.choose(c, false) }

// ConfirmImport saves the choices and lets the run bring the items over.
func (s Handlers) ConfirmImport(c *gin.Context) { s.choose(c, true) }

func (s Handlers) choose(c *gin.Context, confirm bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.BadRequest, "Reload the page and try again.")
		return
	}
	var input Choices
	if !base.BindUpTo(c, &input, 1<<18) {
		return
	}
	if input.Statuses == nil {
		input.Statuses = map[string]uuid.UUID{}
	}
	if input.People == nil {
		input.People = map[string]*uuid.UUID{}
	}
	mapping, _ := json.Marshal(input)
	changed, err := s.Queries.SaveImportChoices(c.Request.Context(), queries.SaveImportChoicesParams{ID: id, Mapping: mapping, Confirm: confirm,
		Key: c.Param("key"), Actor: base.Me(c).ID})
	if err != nil {
		log.Printf("Import %s could not keep what was chosen: %v", id, err)
		base.Problem(c, base.Internal, product.Name+" could not save what you chose. Try again.")
		return
	}
	if changed == 0 {
		base.Problem(c, base.Conflict, "This import is not waiting any more, or a status or person you chose is gone. Reload the page.")
		return
	}
	c.Status(204)
}

// SuggestMatches asks Pilot to match what the rules left open. Nothing is saved: the page fills in what it answers.
func (s Handlers) SuggestMatches(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	// The server's normal deadline is shorter than a model call.
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(pilot.AskOnceTime + 15*time.Second))
	suggested, err := s.Service.SuggestMatches(c.Request.Context(), c.Param("key"), id, base.Me(c).ID)
	refusal, refused := errors.AsType[pilot.Refusal](err)
	switch {
	case refused:
		base.Status(c, refusal.Status, refusal.Message)
	case errors.Is(err, pgx.ErrNoRows):
		base.Problem(c, base.Conflict, "This import is not waiting any more. Reload the page.")
	case err != nil:
		base.Fail(c, err)
	default:
		c.JSON(200, suggested)
	}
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

type ListImportsAnswer struct {
	Runs   []importRun               `json:"runs"`
	States []queries.ImportStatesRow `json:"states"`
	// Members are who can be given work, while an import waits for that.
	Members   []Member `json:"members"`
	CanImport bool     `json:"canImport"`
}

type Member struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type StartImportAnswer struct {
	ID uuid.UUID `json:"id"`
}

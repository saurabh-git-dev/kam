package pilot

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/ai"
	"kam/internal/core/backups"
	"kam/internal/core/base"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const aiTimeout = 90 * time.Second

var errTooLong = Refusal{Status: 502, Message: "This is too long for the AI to read."}

var errUnreadable = Refusal{Status: 502, Message: "The answer could not be read. Try again."}

func aiError(c *gin.Context, err error) {
	if refusal, ok := errors.AsType[Refusal](err); ok {
		base.Status(c, refusal.Status, refusal.Message)
		return
	}
	base.ItemError(c, err)
}

// Status tells the web app where to offer AI. It holds no key details, spending or limits.
func (s Handlers) Status(c *gin.Context) {
	person := base.Me(c)
	settings, err := s.Queries.Settings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	projects, err := s.Queries.ProjectSettings(c.Request.Context(), person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	hosts, err := s.codeHostKinds(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	shown := make([]ProjectSetting, len(projects))
	for i, p := range projects {
		shown[i] = ProjectSetting{ID: p.ID, Key: p.Key, Name: p.Name, Mode: p.Mode, Allowed: p.Allowed, CanManage: p.CanManage, CanEdit: p.CanEdit,
			ReadFiles: p.ReadFiles, ReadCode: p.ReadCode, ReadSource: p.ReadSource, InComments: p.InComments}
	}
	answer := StatusAnswer{Enabled: settings.Enabled && settings.HasProvider && access.Can(person.Permissions, "pilot.use"), Projects: shown, CodeHosts: hosts, Models: []ai.Available{}}
	if answer.Enabled {
		web, err := s.Service.Web(c.Request.Context())
		if err != nil {
			base.ItemError(c, err)
			return
		}
		answer.Web = web.On
		if answer.Models, answer.ChatDefault, err = s.Service.SessionChoices(c.Request.Context()); err != nil {
			base.ItemError(c, err)
			return
		}
	}
	c.JSON(200, answer)
}

func (s Handlers) codeHostKinds(c *gin.Context) ([]string, error) {
	ctx := c.Request.Context()
	kinds := []string{}
	remotes, err := s.Service.CodeHosts.Remotes(ctx)
	if err != nil {
		return nil, err
	}
	for _, remote := range remotes {
		if name := remote.KindName(); name != "" && !slices.Contains(kinds, name) {
			kinds = append(kinds, name)
		}
	}
	return kinds, nil
}

func (s Handlers) Settings(c *gin.Context) {
	settings, err := s.Queries.Settings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if settings.Unsaved {
		settings.PersonDailyAllowance, settings.TeamMonthlyAllowance = new(2.0), new(50.0)
	}
	usage, err := s.Queries.SpentByPerson(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, SettingsAnswer{Enabled: settings.Enabled, HasProvider: settings.HasProvider, PersonDailyAllowance: settings.PersonDailyAllowance, PersonMonthlyAllowance: settings.PersonMonthlyAllowance,
		TeamMonthlyAllowance: settings.TeamMonthlyAllowance, Usage: usage, WebMode: settings.WebMode, WebSites: settings.WebSites, ArchivedDays: settings.ArchivedDays})
}

func (s Handlers) SaveSettings(c *gin.Context) {
	var input SaveSettingsInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.WebMode != nil {
		var wrong string
		if input.WebSites, wrong = webSites(input.WebSites); wrong == "" && *input.WebMode == "list" && len(input.WebSites) == 0 {
			wrong = "Add at least one website that Pilot may read."
		}
		if wrong != "" {
			problems = append(problems, base.FieldError{Pointer: "#/webSites", Detail: wrong})
		}
		if *input.WebMode == "" {
			problems = append(problems, base.FieldError{Pointer: "#/webMode", Detail: "Use one of: off, list, any."})
		}
	} else {
		input.WebSites = nil
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	old, err := s.Queries.Settings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if input.Enabled && !old.HasProvider {
		aiError(c, Refusal{Status: 409, Message: "Add an AI provider under Integrations before turning AI on."})
		return
	}
	params := queries.ConfigureParams{Enabled: input.Enabled, PersonDailyAllowance: input.PersonDailyAllowance, PersonMonthlyAllowance: input.PersonMonthlyAllowance,
		TeamMonthlyAllowance: input.TeamMonthlyAllowance, WebMode: input.WebMode, WebSites: input.WebSites, ArchivedDays: input.ArchivedDays}
	if err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.Configure(ctx, params); err != nil {
			return err
		}
		return backups.SettleAdminNotice(ctx, tx, tokenLimitsNotice)
	}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

var siteName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

func webSites(typed []string) (names []string, wrong string) {
	names = []string{}
	for _, one := range typed {
		name := strings.ToLower(strings.TrimSpace(one))
		name = strings.TrimPrefix(strings.TrimPrefix(name, "https://"), "http://")
		name, _, _ = strings.Cut(name, "/")
		name = strings.TrimPrefix(name, "*.")
		if name == "" || slices.Contains(names, name) {
			continue
		}
		if !siteName.MatchString(name) {
			return nil, "“" + support.Cut(one, 80) + "” is not the name of a website. Write it like docs.example.org."
		}
		names = append(names, name)
	}
	if len(names) > 50 {
		return nil, "Use 50 websites at most."
	}
	return names, ""
}

func (s Handlers) SetProjectSettings(c *gin.Context) {
	var input SetProjectSettingsInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Mode != nil && *input.Mode == "" {
		problems = append(problems, base.FieldError{Pointer: "#/mode", Detail: "Use one of: off, read, propose."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	person := base.Me(c)
	count, err := s.Queries.SetProjectSettings(c.Request.Context(), queries.SetProjectSettingsParams{Key: c.Param("key"), Mode: input.Mode, ReadFiles: input.ReadFiles, ReadCode: input.ReadCode, ReadSource: input.ReadSource, InComments: input.InComments, Actor: person.ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if count == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

func (s Handlers) aiProjects(c *gin.Context) (engine.Caller, []queries.ProjectSettingsRow, error) {
	person := base.Me(c)
	who := engine.Caller{Person: person.ID}
	settings, err := s.Queries.Settings(c.Request.Context())
	if err != nil {
		return who, nil, err
	}
	if !settings.Enabled || !settings.HasProvider {
		return who, nil, Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
	}
	projects, err := s.Queries.ProjectSettings(c.Request.Context(), who.Person)
	AllowProjects(&who, projects)
	LeaveOutArchived(&who, projects)
	return who, projects, err
}

func (s Handlers) aiCaller(c *gin.Context) (engine.Caller, pgtype.UUID, error) {
	who, projects, err := s.aiProjects(c)
	if err != nil {
		return who, pgtype.UUID{}, err
	}
	for _, p := range projects {
		if p.Key != c.Param("key") {
			continue
		}
		if p.Mode == "off" {
			err = Refusal{Status: 409, Message: "AI is turned off in this project."}
		}
		return who, pgtype.UUID{Bytes: p.ID, Valid: true}, err
	}
	return who, pgtype.UUID{}, pgx.ErrNoRows
}

// askModel makes one model call within the workspace's limits and records what it cost.
// It keeps going when the person closes the page, because the call is billed either way.
func (s Handlers) askModel(c *gin.Context, who engine.Caller, project pgtype.UUID, feature string, request engine.Request) (string, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), aiTimeout)
	defer cancel()
	// The server's normal deadlines are shorter than a model call.
	writer := http.NewResponseController(c.Writer)
	_ = writer.SetReadDeadline(time.Now().Add(aiTimeout + 15*time.Second))
	_ = writer.SetWriteDeadline(time.Now().Add(aiTimeout + 15*time.Second))

	providers, err := s.Service.Providers(ctx, TaskSummary, "")
	if err != nil {
		return "", err
	}
	asking, err := s.Service.Begin(ctx, &providers, who, Request{Surface: "summary", Kind: KindSummary, Project: project})
	if err != nil {
		return "", err
	}
	answer, failure := providers.Complete(ctx, request)
	asking.End(ctx, Ended(failure))
	if failure != nil {
		return "", completeProblem(feature, failure)
	}
	return answer.Text, nil
}

type SaveSettingsInput struct {
	Enabled bool `json:"enabled,omitempty"`
	// The allowances are in dollars: per person a day and a month, and for everyone a month. Left out, there is no
	// such limit. A million also catches a mistyped number.
	PersonDailyAllowance   *float64 `json:"personDailyAllowance,omitempty" check:"min=0,max=1000000"`
	PersonMonthlyAllowance *float64 `json:"personMonthlyAllowance,omitempty" check:"min=0,max=1000000"`
	TeamMonthlyAllowance   *float64 `json:"teamMonthlyAllowance,omitempty" check:"min=0,max=1000000"`
	// Without these, what was saved stays.
	WebMode  *string  `json:"webMode,omitempty" enum:"off,list,any"`
	WebSites []string `json:"webSites,omitempty" check:"max=1400" doc:"Up to 50 websites once repeats are left out."`
	// ArchivedDays is how long an archived session of a surface other than the web chat stays after it was last opened.
	ArchivedDays *int32 `json:"archivedDays,omitempty" check:"min=1,max=3650"`
}

type SetProjectSettingsInput struct {
	Mode       *string `json:"mode,omitempty" enum:"off,read,propose,act"`
	ReadFiles  *bool   `json:"readFiles,omitempty"`
	ReadCode   *bool   `json:"readCode,omitempty"`
	ReadSource *bool   `json:"readSource,omitempty"`
	InComments *bool   `json:"inComments,omitempty"`
}

type ProjectSetting struct {
	ID   uuid.UUID `json:"id"`
	Key  string    `json:"key"`
	Name string    `json:"name"`
	Mode string    `json:"mode" enum:"off,read,propose,act"`
	// Allowed is the mode that holds, at most the highest one the team allows.
	Allowed    string `json:"allowed" enum:"off,read,propose,act"`
	CanManage  bool   `json:"canManage"`
	CanEdit    bool   `json:"canEdit"`
	ReadFiles  bool   `json:"readFiles"`
	ReadCode   bool   `json:"readCode"`
	ReadSource bool   `json:"readSource"`
	InComments bool   `json:"inComments"`
}

type StatusAnswer struct {
	Enabled   bool             `json:"enabled"`
	Projects  []ProjectSetting `json:"projects"`
	CodeHosts []string         `json:"codeHosts"`
	// Models are what a chat may ask; ChatDefault is what a new chat starts with, null when none is set.
	Models      []ai.Available `json:"models"`
	ChatDefault *SessionChoice `json:"chatDefault" nullable:"true"`
	// Web is whether a chat may be let read the web. Only models with web tools then use it.
	Web bool `json:"web"`
}

type SettingsAnswer struct {
	Enabled     bool `json:"enabled"`
	HasProvider bool `json:"hasProvider"`
	// The allowances are in dollars. Null is no limit.
	PersonDailyAllowance   *float64 `json:"personDailyAllowance" nullable:"true"`
	PersonMonthlyAllowance *float64 `json:"personMonthlyAllowance" nullable:"true"`
	TeamMonthlyAllowance   *float64 `json:"teamMonthlyAllowance" nullable:"true"`
	// Usage is what each person used this month, the one who spent most first.
	Usage        []queries.SpentByPersonRow `json:"usage"`
	WebMode      string                     `json:"webMode" enum:"off,list,any"`
	WebSites     []string                   `json:"webSites"`
	ArchivedDays int32                      `json:"archivedDays"`
}

// tokenLimitsNotice asks an admin to set the limits in tokens; older versions had them in dollars.
const tokenLimitsNotice = "ai_token_limits"

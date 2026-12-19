package pilot

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"kam/internal/core/access"
	"kam/internal/core/backups"
	"kam/internal/core/base"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const aiTimeout = 90 * time.Second

var claudeKey = regexp.MustCompile(`^[\x21-\x7e]{20,300}$`)

var errUnreadable = Refusal{Status: 502, Message: "The answer could not be read. Try again."}

func aiError(c *gin.Context, err error) {
	if refusal, ok := errors.AsType[Refusal](err); ok {
		base.Status(c, refusal.Status, refusal.Message)
		return
	}
	base.ItemError(c, err)
}

// AIStatus tells the web app where to offer AI. It holds no key details, spending or limits.
func (s Handlers) AIStatus(c *gin.Context) {
	person := base.Me(c)
	settings, err := s.Queries.AISettings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	projects, err := s.Queries.AIProjects(c.Request.Context(), person.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	hosts, err := s.codeHostKinds(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	shown := make([]AIProject, len(projects))
	for i, p := range projects {
		shown[i] = AIProject(p)
	}
	c.JSON(200, AIStatusAnswer{Enabled: settings.Enabled && settings.HasProvider && access.Can(person.Permissions, "ai.use"), Projects: shown, CodeHosts: hosts})
}

// codeHostKinds names the kinds of code hosts that are connected, such as GitHub and Forgejo, for the settings that
// let Pilot read what is linked on them.
func (s Handlers) codeHostKinds(c *gin.Context) ([]string, error) {
	ctx := c.Request.Context()
	kinds := []string{}
	places, err := s.Service.CodeHosts.Places(ctx)
	if err != nil {
		return nil, err
	}
	for _, place := range places {
		if name := place.KindName(); name != "" && !slices.Contains(kinds, name) {
			kinds = append(kinds, name)
		}
	}
	return kinds, nil
}

func (s Handlers) AISettings(c *gin.Context) {
	settings, err := s.Queries.AISettings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	usage, err := s.Queries.AIUsageByPerson(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, AISettingsAnswer{Enabled: settings.Enabled, HasProvider: settings.HasProvider, KeepUnclear: settings.KeepUnclear, PersonDailyTokens: settings.PersonDailyTokens, MonthlyTokens: settings.MonthlyTokens, Usage: usage, WebMode: settings.WebMode, WebSites: settings.WebSites})
}

func (s Handlers) SaveAISettings(c *gin.Context) {
	var input SaveAISettingsInput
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
	old, err := s.Queries.AISettings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if input.Enabled && !old.HasProvider {
		aiError(c, Refusal{Status: 409, Message: "Add an AI provider under Integrations before turning AI on."})
		return
	}
	params := queries.ConfigureAIParams{Enabled: input.Enabled, PersonDailyTokens: input.PersonDailyTokens, MonthlyTokens: input.MonthlyTokens, WebMode: input.WebMode, WebSites: input.WebSites, KeepUnclear: input.KeepUnclear}
	if err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.ConfigureAI(ctx, params); err != nil {
			return err
		}
		// The limits are set in tokens now, so the notice that asked for that is done.
		return backups.SettleAdminNotice(ctx, tx, tokenLimitsNotice)
	}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

var siteName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// webSites takes the names out of what someone typed, such as https://docs.example.org/start. It also says what is wrong.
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

func (s Handlers) SetAIProject(c *gin.Context) {
	var input SetAIProjectInput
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
	count, err := s.Queries.SetAIProject(c.Request.Context(), queries.SetAIProjectParams{Key: c.Param("key"), Mode: input.Mode, ReadFiles: input.ReadFiles, ReadCode: input.ReadCode, ReadSource: input.ReadSource, InComments: input.InComments, Actor: person.ID})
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

// aiProjects finds where this person can use AI. It refuses when AI is off for the workspace.
func (s Handlers) aiProjects(c *gin.Context) (assistant.Caller, []queries.AIProjectsRow, error) {
	person := base.Me(c)
	who := assistant.Caller{Person: person.ID}
	settings, err := s.Queries.AISettings(c.Request.Context())
	if err != nil {
		return who, nil, err
	}
	if !settings.Enabled || !settings.HasProvider {
		return who, nil, Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
	}
	projects, err := s.Queries.AIProjects(c.Request.Context(), who.Person)
	AllowProjects(&who, projects)
	return who, projects, err
}

// aiCaller does the same for one project, and refuses when AI is off there.
func (s Handlers) aiCaller(c *gin.Context) (assistant.Caller, pgtype.UUID, error) {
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

// askClaude makes one model call within the workspace's limits and records what it cost.
// It keeps going when the person closes the page, because the call is billed either way.
func (s Handlers) askClaude(c *gin.Context, who assistant.Caller, project pgtype.UUID, feature string, request assistant.Request) (string, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), aiTimeout)
	defer cancel()
	// The server's normal deadlines are shorter than a model call.
	writer := http.NewResponseController(c.Writer)
	_ = writer.SetReadDeadline(time.Now().Add(aiTimeout + 15*time.Second))
	_ = writer.SetWriteDeadline(time.Now().Add(aiTimeout + 15*time.Second))

	providers, err := s.Service.Providers(ctx)
	if err != nil {
		return "", err
	}
	usage, err := s.Service.ReserveAI(ctx, who, project, feature, assistant.Reserve(request))
	if err != nil {
		return "", err
	}
	answer, failure := providers.Complete(ctx, request)
	status, held := "done", int64(0)
	if failure != nil {
		status = "failed"
		// A timeout or dropped connection may still be billed, so its reserved tokens stay.
		if answer.Model == "" && !assistant.Unbilled(failure) {
			held = assistant.Reserve(request)
		}
	}
	s.Service.FinishAI(ctx, usage, status, answer.Model, answer.Usage, held)
	switch {
	case failure == nil:
		return answer.Text, nil
	case errors.Is(failure, assistant.ErrKey):
		return "", Refusal{Status: 502, Message: KeyProblem}
	case errors.Is(failure, assistant.ErrDeclined):
		return "", Refusal{Status: 422, Message: "The AI declined to answer this."}
	}
	log.Printf("AI request failed (%s, %s)", feature, assistant.Reason(failure))
	if assistant.Failure(failure) == "balance" {
		return "", Refusal{Status: 502, Message: BalanceProblem}
	}
	return "", Refusal{Status: 502, Message: "The AI did not answer. Try again shortly."}
}

// ItemSummary reads the saved summary and reports whether the item changed since. It never calls Claude.
func (s Handlers) ItemSummary(c *gin.Context) { s.summarizeItem(c, false) }

// RefreshItemSummary writes a new summary only when the item changed, unless the person asks to write it again.
func (s Handlers) RefreshItemSummary(c *gin.Context) { s.summarizeItem(c, true) }

func (s Handlers) summarizeItem(c *gin.Context, write bool) {
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input SummarizeItemInput
	if write && !base.Bind(c, &input) {
		return
	}
	who, project, err := s.aiCaller(c)
	if err != nil {
		aiError(c, err)
		return
	}
	ctx, key := c.Request.Context(), c.Param("key")
	source, err := assistant.Tools{Queries: s.Queries, DB: s.DB}.Item(ctx, who, key, id)
	if errors.Is(err, assistant.ErrNotFound) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	mark := assistant.Fingerprint(source, settings.SummaryInstructions)
	saved, err := s.Queries.GetAISummary(ctx, queries.GetAISummaryParams{Key: key, ItemID: id, Actor: who.Person})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		base.ItemError(c, err)
		return
	}
	// A summary saved in an older format counts as missing, so the next request replaces it.
	note, bad := assistant.ParseItemNote(saved.Body)
	found := err == nil && bad == nil
	current := found && bytes.Equal(saved.SourceHash, mark)
	if !write || current && !input.Again {
		if !found {
			c.JSON(200, NoItemSummary{})
			return
		}
		c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: saved.CreatedAt, Changed: !current})
		return
	}
	body, err := s.askClaude(c, who, project, "item_summary", assistant.ItemSummary(source, settings.SummaryInstructions, s.Service.Today(ctx, who.Person)))
	if err != nil {
		aiError(c, err)
		return
	}
	if note, err = assistant.ParseItemNote(body); err != nil {
		aiError(c, errUnreadable)
		return
	}
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	created, err := s.Queries.SaveAISummary(save, queries.SaveAISummaryParams{Key: key, ItemID: id, Body: body, SourceHash: mark, Actor: who.Person})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ItemSummaryAnswer{Note: note, CreatedAt: created, Changed: false})
}

// ProjectSummary is written fresh each time and not saved.
func (s Handlers) ProjectSummary(c *gin.Context) {
	who, project, err := s.aiCaller(c)
	if err != nil {
		aiError(c, err)
		return
	}
	source, err := assistant.Tools{Queries: s.Queries, DB: s.DB}.Project(c.Request.Context(), who, c.Param("key"))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	settings, err := s.Queries.AISettings(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	body, err := s.askClaude(c, who, project, "project_summary", assistant.ProjectSummary(source, settings.SummaryInstructions, s.Service.Today(c.Request.Context(), who.Person)))
	if err != nil {
		aiError(c, err)
		return
	}
	note, err := assistant.ParseProjectNote(body)
	if err != nil {
		aiError(c, errUnreadable)
		return
	}
	c.JSON(200, ProjectSummaryAnswer{Note: note, CreatedAt: time.Now()})
}

// SaveAISettingsInput is what SaveAISettings reads.
type SaveAISettingsInput struct {
	Enabled bool `json:"enabled,omitempty"`
	// The limits count input and output tokens, up to 100 billion, which also catches a mistyped number.
	PersonDailyTokens int64 `json:"personDailyTokens,omitempty" check:"min=0,max=100000000000"`
	MonthlyTokens     int64 `json:"monthlyTokens,omitempty" check:"min=0,max=100000000000"`
	// Without these, what was saved stays.
	WebMode     *string  `json:"webMode,omitempty" enum:"off,list,any"`
	WebSites    []string `json:"webSites,omitempty" check:"max=1400" doc:"Up to 50 websites once repeats are left out."`
	KeepUnclear *bool    `json:"keepUnclear,omitempty"`
}

// SetAIProjectInput is what SetAIProject reads.
type SetAIProjectInput struct {
	Mode       *string `json:"mode,omitempty" enum:"off,read,propose"`
	ReadFiles  *bool   `json:"readFiles,omitempty"`
	ReadCode   *bool   `json:"readCode,omitempty"`
	ReadSource *bool   `json:"readSource,omitempty"`
	InComments *bool   `json:"inComments,omitempty"`
}

// SummarizeItemInput is what RefreshItemSummary reads. Again writes a new summary though the item has not changed.
type SummarizeItemInput struct {
	Again bool `json:"again,omitempty"`
}

// AIProject is a project where the person may use Pilot, and what Pilot may do there.
type AIProject struct {
	ID         uuid.UUID `json:"id"`
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	Mode       string    `json:"mode" enum:"off,read,propose"`
	CanManage  bool      `json:"canManage"`
	CanEdit    bool      `json:"canEdit"`
	ReadFiles  bool      `json:"readFiles"`
	ReadCode   bool      `json:"readCode"`
	ReadSource bool      `json:"readSource"`
	InComments bool      `json:"inComments"`
}

// AIStatusAnswer says whether the person can use Pilot, and where.
type AIStatusAnswer struct {
	Enabled   bool        `json:"enabled"`
	Projects  []AIProject `json:"projects"`
	CodeHosts []string    `json:"codeHosts"`
}

// AISettingsAnswer is the AI settings of this kam and this month's use. The limits and the use are in tokens.
type AISettingsAnswer struct {
	Enabled           bool                         `json:"enabled"`
	HasProvider       bool                         `json:"hasProvider"`
	KeepUnclear       bool                         `json:"keepUnclear"`
	PersonDailyTokens int64                        `json:"personDailyTokens"`
	MonthlyTokens     int64                        `json:"monthlyTokens"`
	Usage             []queries.AIUsageByPersonRow `json:"usage"`
	WebMode           string                       `json:"webMode" enum:"off,list,any"`
	WebSites          []string                     `json:"webSites"`
}

// tokenLimitsNotice asks an admin to set the limits in tokens, after migration 0021 dropped those in dollars.
const tokenLimitsNotice = "ai_token_limits"

// NoItemSummary says that the item has no summary yet.
type NoItemSummary struct {
	Note *assistant.ItemNote `json:"note"`
}

// ItemSummaryAnswer is the summary of an item. Changed says that the item changed since it was written.
type ItemSummaryAnswer struct {
	Note      assistant.ItemNote `json:"note"`
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	Changed   bool               `json:"changed"`
}

// ProjectSummaryAnswer is a summary of a project, written fresh and not saved.
type ProjectSummaryAnswer struct {
	Note      assistant.ProjectNote `json:"note"`
	CreatedAt time.Time             `json:"createdAt"`
}

package notifications

import (
	"errors"
	"slices"

	"kam/internal/core/base"
	"kam/internal/core/inbox"
	"kam/internal/core/notifications/queries"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

func (s Handlers) NotificationPreferences(c *gin.Context) {
	actor := base.Me(c)
	rows, err := s.Queries.NotificationPlaces(c.Request.Context(), actor.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	places := make([]PlaceSettings, len(rows))
	for i, r := range rows {
		places[i] = PlaceSettings{r.Provider, r.Customized, base.Raw[[]Rule](r.Rules), base.Raw[[]Rule](r.DefaultRules)}
	}
	quiet, err := s.Queries.QuietHours(c.Request.Context(), actor.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, NotificationPreferencesAnswer{EmailAvailable: s.Email != nil, Places: places, Events: Events, Quiet: quiet})
}

// refused adds the fields that notifications refused to the problems of a body, and answers 400 at once for a
// refusal that is not about a field.
func refused(c *gin.Context, problems []base.FieldError, err error) ([]base.FieldError, bool) {
	var wrong Invalid
	switch {
	case err == nil:
	case errors.As(err, &wrong):
		for _, one := range wrong {
			problems = append(problems, base.FieldError{Pointer: one.Pointer, Detail: one.Detail})
		}
	default:
		base.Problem(c, base.BadRequest, "")
		return nil, false
	}
	return problems, true
}

// SetQuietHours saves when someone is not to be disturbed. What waits is held or let go to match.
func (s Handlers) SetQuietHours(c *gin.Context) {
	var input Quiet
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if problems, ok = refused(c, problems, input.Validate()); !ok || base.Refuse(c, problems...) {
		return
	}
	actor := base.Me(c)
	s.quietChange(c, func(q *queries.Queries) (int64, error) {
		return q.SetQuietHours(c.Request.Context(), queries.SetQuietHoursParams{PersonID: actor.ID, Enabled: input.Enabled,
			Days: input.Days, Start: input.Start, Finish: input.End, UrgentThrough: input.UrgentThrough})
	})
}

// SnoozeNotifications pauses Slack, email and Web Push once: for an hour, until tomorrow or until Monday, or no more.
func (s Handlers) SnoozeNotifications(c *gin.Context) {
	var input SnoozeNotificationsInput
	if !base.Bind(c, &input) {
		return
	}
	actor := base.Me(c)
	s.quietChange(c, func(q *queries.Queries) (int64, error) {
		return q.SnoozeNotifications(c.Request.Context(), queries.SnoozeNotificationsParams{PersonID: actor.ID, Until: input.Until})
	})
}

func (s Handlers) quietChange(c *gin.Context, save func(*queries.Queries) (int64, error)) {
	actor := base.Me(c)
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	n, err := save(q)
	if err == nil && n == 1 {
		err = q.HoldNotifications(ctx, actor.ID)
	}
	if err == nil && n == 1 {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if n != 1 {
		base.Problem(c, base.BadRequest, "")
		return
	}
	c.Status(204)
}

// SetNotificationPlace replaces the settings of one place. What waits for it follows the new rules.
func (s Handlers) SetNotificationPlace(c *gin.Context) {
	var input Place
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	provider := c.Param("provider")
	if !slices.Contains(Places, provider) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if problems, ok = refused(c, problems, input.Validate(provider)); !ok {
		return
	}
	if provider == "email" && len(input.Rules) > 0 && s.Email == nil {
		problems = append(problems, base.FieldError{Pointer: "#/rules", Detail: "Email is not set up on this " + product.Name + "."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	actor := base.Me(c)
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	id, err := q.SaveNotificationPlace(ctx, queries.SaveNotificationPlaceParams{PersonID: actor.ID, Provider: provider})
	for i, r := range input.Rules {
		if err != nil {
			break
		}
		err = q.AddNotificationRule(ctx, queries.AddNotificationRuleParams{PlaceID: id, Position: int32(i), EveryMinutes: r.EveryMinutes,
			Events: r.Events, Priorities: r.Priorities, Relations: r.Relations, Projects: r.Projects})
	}
	if err == nil {
		err = q.RescheduleNotifications(ctx, queries.RescheduleNotificationsParams{PersonID: actor.ID, Provider: provider})
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// ResetNotificationPlace brings one place back to the defaults.
func (s Handlers) ResetNotificationPlace(c *gin.Context) {
	provider := c.Param("provider")
	if !slices.Contains(Places, provider) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	actor := base.Me(c)
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	err = q.ResetNotificationPlace(ctx, queries.ResetNotificationPlaceParams{PersonID: actor.ID, Provider: provider})
	if err == nil {
		err = q.RescheduleNotifications(ctx, queries.RescheduleNotificationsParams{PersonID: actor.ID, Provider: provider})
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) WebNotifications(c *gin.Context) {
	actor := base.Me(c)
	ctx := c.Request.Context()
	d, err := s.deliveryStatus(c)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if d.Push {
		base.List(c, []inbox.Entry{}, "")
		return
	}
	rows, err := s.Service.ClaimAlerts(ctx, actor.ID, false)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	// Tabs opened before web alerts shared the inbox response still poll
	// with the original actor and id field names.
	alerts := make([]WebAlert, len(rows))
	for i, row := range rows {
		// The original client printed "actor · field" verbatim.
		if c.Query("format") != "structured" {
			row.Field = LegacyWebAction(row)
		}
		alerts[i] = WebAlert{Entry: row, Actor: row.ActorName, ID: row.ActivityID}
	}
	base.List(c, alerts, "")
}

// LiveChanges is how someone wants changes shown on an open board, and whether a chime plays.
func (s Handlers) LiveChanges(c *gin.Context) {
	actor := base.Me(c)
	row, err := s.Queries.LiveChangeSettings(c.Request.Context(), actor.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, row)
}

func (s Handlers) SetLiveChanges(c *gin.Context) {
	var input SetLiveChangesInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.SoundMinutes != 1 && input.SoundMinutes != 5 && input.SoundMinutes != 15 {
		problems = append(problems, base.FieldError{Pointer: "#/soundMinutes", Detail: "Use 1, 5 or 15 minutes."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	actor := base.Me(c)
	n, err := s.Queries.SetLiveChangeSettings(c.Request.Context(), queries.SetLiveChangeSettingsParams{
		PersonID: actor.ID, ShowOnBoard: *input.ShowOnBoard, Sound: *input.Sound, SoundMinutes: input.SoundMinutes,
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if n != 1 {
		base.Problem(c, base.BadRequest, "")
		return
	}
	c.Status(204)
}

// PlaceSettings is one place that tells a person, with what kam sends there when they changed nothing. Each rule
// lists its own events.
type PlaceSettings struct {
	Provider     string           `json:"provider" enum:"inbox,slack,email,web"`
	Customized   bool             `json:"customized"`
	Rules        base.Raw[[]Rule] `json:"rules"`
	DefaultRules base.Raw[[]Rule] `json:"defaultRules"`
}

// SnoozeNotificationsInput is what SnoozeNotifications reads.
type SnoozeNotificationsInput struct {
	// The pauses of Snoozes; a test keeps them the same.
	Until string `json:"until" check:"required" enum:"hour,tomorrow,monday,off"`
}

// WebAlert is an inbox entry with the field names of tabs opened before the names changed.
type WebAlert struct {
	inbox.Entry
	Actor string `json:"actor"`
	ID    int64  `json:"id"`
}

// WebNotificationsQuery is the query that WebNotifications reads.
type WebNotificationsQuery struct {
	Format string `json:"format,omitempty"`
}

// SetLiveChangesInput is what SetLiveChanges reads.
type SetLiveChangesInput struct {
	ShowOnBoard  *bool `json:"showOnBoard" check:"required"`
	Sound        *bool `json:"sound" check:"required"`
	SoundMinutes int32 `json:"soundMinutes" check:"min=1,max=15"`
}

// NotificationPreferencesAnswer is what tells the person, where and when.
type NotificationPreferencesAnswer struct {
	EmailAvailable bool                  `json:"emailAvailable"`
	Places         []PlaceSettings       `json:"places"`
	Events         []string              `json:"events" enum:"mention watched,mention unwatched,assignment,reminder,unblocked,state,comment,assignee,due date,archive,other,title,description,label,priority,start date,cycle,module,snooze"`
	Quiet          queries.QuietHoursRow `json:"quiet"`
}

package notifications

import (
	"context"

	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"kam/internal/contracts/points/notification"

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
		places[i] = PlaceSettings{r.Provider, r.Customized, base.Raw[[]Rule](r.Rules), base.Raw[[]Rule](r.DefaultRules), r.Reminders, r.Reachable}
	}
	quiet, err := s.quietHours(c.Request.Context(), actor.ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, NotificationPreferencesAnswer{Places: places, Events: Events, Quiet: quiet})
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

// SnoozeNotifications pauses every notification channel but the inbox once: for an hour, until tomorrow or until Monday, or no more.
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
		err = RescheduleForQuietHours(ctx, tx, actor.ID)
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
	channel, found := notification.Lookup(provider)
	if !found {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if problems, ok = refused(c, problems, input.Validate(channel.Timing)); !ok {
		return
	}
	// Rules of a channel that core sends through wait for it to be set up. One that core delivers itself, such as the
	// notices of an open page, works without.
	if len(input.Rules) > 0 && channel.Send != nil {
		ready, err := s.Service.Ready(c.Request.Context(), provider, channel)
		if err != nil {
			base.ItemError(c, err)
			return
		}
		if !ready {
			problems = append(problems, base.FieldError{Pointer: "#/rules", Detail: channel.Name + " is not set up on this " + product.Name + "."})
		}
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
		err = q.AddNotificationRule(ctx, queries.AddNotificationRuleParams{PlaceID: id, Position: int32(i), Schedule: r.Schedule, Minutes: r.Minutes,
			Day: r.Day, At: timeOfDay(r.At), Events: r.Events, Priorities: r.Priorities, Relations: r.Relations, Projects: r.Projects, Scope: r.Scope, Enabled: *r.Enabled})
	}
	if err == nil {
		err = Reschedule(ctx, tx, actor.ID, provider)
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

func (s Handlers) ResetNotificationPlace(c *gin.Context) {
	provider := c.Param("provider")
	if _, found := notification.Lookup(provider); !found {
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
		err = Reschedule(ctx, tx, actor.ID, provider)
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
	d, err := s.Queries.DeliveryStatus(c.Request.Context(), grantOf(c))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if d.Push {
		base.List(c, []inbox.ItemEntryDetail{}, "")
		return
	}
	rows, err := s.Service.ClaimAlerts(ctx, actor.ID, false)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, rows, "")
}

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
	Provider     string           `json:"provider"`
	Customized   bool             `json:"customized"`
	Rules        base.Raw[[]Rule] `json:"rules"`
	DefaultRules base.Raw[[]Rule] `json:"defaultRules"`
	Reminders    bool             `json:"reminders" doc:"Whether reminders that name no channels go here. The inbox always gets them."`
	Reachable    bool             `json:"reachable" doc:"Whether the person can get messages here, with their own account where it needs one."`
}

type SetPlaceRemindersInput struct {
	Reminders *bool `json:"reminders" check:"required"`
}

// SetPlaceReminders chooses whether the person's reminders that name no channels of their own go to this channel.
func (s Handlers) SetPlaceReminders(c *gin.Context) {
	var input SetPlaceRemindersInput
	if !base.Bind(c, &input) {
		return
	}
	provider := c.Param("provider")
	channel, found := notification.Lookup(provider)
	if !found || channel.StoresNotices || channel.SendNote == nil {
		base.Problem(c, base.BadRequest, "Reminders can't go to that channel.")
		return
	}
	if _, err := s.Queries.SetPlaceReminders(c.Request.Context(), queries.SetPlaceRemindersParams{PersonID: base.Me(c).ID, Provider: provider, Reminders: *input.Reminders}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

type SnoozeNotificationsInput struct {
	// The pauses of Snoozes; a test keeps them the same.
	Until string `json:"until" check:"required" enum:"hour,tomorrow,monday,off"`
}

type SetLiveChangesInput struct {
	ShowOnBoard  *bool `json:"showOnBoard" check:"required"`
	Sound        *bool `json:"sound" check:"required"`
	SoundMinutes int32 `json:"soundMinutes" check:"min=1,max=15"`
}

type NotificationPreferencesAnswer struct {
	Places []PlaceSettings `json:"places"`
	Events []string        `json:"events" enum:"mention watched,mention unwatched,reply,reaction,assignment,due_reminder,overdue_reminder,unblocked,state,comment,assignee,due date,archive,other,title,description,label,priority,start date,cycle,module,snooze"`
	Quiet  QuietHoursRow   `json:"quiet"`
}

// QuietHoursRow is the person's quiet hours as the settings show them, with when the quiet that covers now ends. The
// name is the one the API has always given it.
type QuietHoursRow struct {
	Enabled       bool               `json:"enabled"`
	Days          []int32            `json:"days"`
	Start         string             `json:"start"`
	End           string             `json:"end"`
	UrgentThrough bool               `json:"urgentThrough"`
	SnoozedUntil  pgtype.Timestamptz `json:"snoozedUntil"`
	QuietUntil    pgtype.Timestamptz `json:"quietUntil"`
	TimeZone      string             `json:"timeZone"`
}

func (s Handlers) quietHours(ctx context.Context, person uuid.UUID) (QuietHoursRow, error) {
	r, err := s.Queries.QuietHours(ctx, person)
	if err != nil {
		return QuietHoursRow{}, err
	}
	until, err := quietUntilNow(ctx, s.Queries, person)
	return QuietHoursRow{Enabled: r.Enabled, Days: r.Days, Start: r.Start, End: r.End, UrgentThrough: r.UrgentThrough,
		SnoozedUntil: r.SnoozedUntil, QuietUntil: until, TimeZone: r.TimeZone}, err
}

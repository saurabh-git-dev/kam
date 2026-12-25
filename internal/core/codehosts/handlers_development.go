package codehosts

import (
	"errors"
	"net/http"

	"kam/internal/contracts/codehost"
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
	"kam/internal/core/items"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// BoardDevelopment gives the links of each card, checking each repository once per viewer. Branches and commits are
// left out.
func (s Handlers) BoardDevelopment(c *gin.Context) {
	result := BoardDevelopmentAnswer{}
	rows, err := s.Queries.BoardCodeLinks(c.Request.Context(), queries.BoardCodeLinksParams{Key: c.Param("key"), Actor: base.Me(c).ID})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusOK, result)
		return
	}
	wanted := map[uuid.UUID][]CodeThing{}
	for _, one := range rows {
		wanted[one.HostID] = append(wanted[one.HostID], CodeThing{RepositoryID: one.RepositoryID, Number: one.Number, Kind: one.Kind})
	}
	views, err := s.viewCodeHosts(c, wanted, false)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	for _, view := range views {
		for _, row := range rows {
			if row.HostID != view.ID {
				continue
			}
			if link, ok := view.Link(row.RepositoryID, row.Number, row.Kind, row.Title, row.State); ok {
				result[row.ItemID.String()] = append(result[row.ItemID.String()], link)
			}
		}
	}
	c.JSON(http.StatusOK, result)
}

// ItemDevelopment lists the work on an item at every host. Each repository is checked with the viewer's own account, so
// project access alone never reveals it.
func (s Handlers) ItemDevelopment(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	result := &ItemDevelopmentAnswer{Activity: []DevelopmentEvent{}, Hidden: []HiddenLink{}, Hosts: []CodeHostView{},
		Links: []DevelopmentLink{}, SettingsPath: base.AccountsPath, Status: "unavailable"}
	rule, err := s.Queries.ItemMergeRule(c.Request.Context(), queries.ItemMergeRuleParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	if err == nil {
		result.DoneWhenMerged = &rule
	} else if !errors.Is(err, pgx.ErrNoRows) {
		base.ItemError(c, err)
		return
	}
	s.answerDevelopment(c, items.ItemDetailsParams(scope), result)
}

func (s Handlers) CompleteWhenMerged(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input CompleteWhenMergedInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	var err error
	if *input.On {
		_, err = s.Queries.SetMergeRule(ctx, queries.SetMergeRuleParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	} else if _, err = s.Queries.CanWriteItem(ctx, queries.CanWriteItemParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor}); err == nil {
		err = s.Queries.RemoveMergeRule(ctx, queries.RemoveMergeRuleParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) LinkItemDevelopment(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input LinkItemDevelopmentInput
	if !base.Bind(c, &input) {
		return
	}
	app, ok, err := s.Service.AppHost(c.Request.Context())
	if err != nil {
		base.ItemError(c, err)
		return
	}
	var path, kind string
	var number int64
	if ok {
		path, kind, number, ok = app.Pages.ParseURL(input.URL)
	}
	if !ok {
		s.linkCodeHostSubject(c, items.ItemDetailsParams(scope), input.URL)
		return
	}
	if _, err := s.Queries.CanWriteItem(c.Request.Context(), queries.CanWriteItemParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor}); err != nil {
		base.ItemError(c, err)
		return
	}
	ctx, cancel := CodeHostContext(c.Request.Context())
	defer cancel()
	account, err := app.Reach.As(ctx, base.Me(c).ID)
	if err != nil {
		base.Problem(c, base.Conflict, "")
		return
	}
	repositoryID, subject, err := account.Fetch(ctx, path, kind, number)
	switch {
	case errors.Is(err, codehost.ErrSignIn):
		base.Problem(c, base.Conflict, "")
		return
	case errors.Is(err, codehost.ErrHidden):
		base.Problem(c, base.Invalid, "")
		return
	case err != nil:
		base.Problem(c, base.Upstream, "")
		return
	}
	if repositoryID <= 0 || subject.Number != number || subject.UpdatedAt.IsZero() {
		base.Problem(c, base.Upstream, "")
		return
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	tq := s.Queries.WithTx(tx)
	if _, err = SaveAppSubject(ctx, tq, app.Key(), repositoryID, subject); err != nil {
		base.ItemError(c, err)
		return
	}
	err = linkByHand(ctx, tx, queries.SaveItemCodeLinkParams{
		ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor,
		Host: app.Key(), RepositoryID: repositoryID, Number: number,
	})
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) UnlinkItemDevelopment(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input UnlinkItemDevelopmentInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Host == "" {
		app, ok, err := s.Service.AppHost(c.Request.Context())
		if err != nil {
			base.ItemError(c, err)
			return
		}
		if ok {
			input.Host = app.Key()
		}
	}
	key, err := s.Service.HostKey(c.Request.Context(), input.Host)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	input.Host = key
	host, err := uuid.Parse(input.Host)
	if input.Ref != "" && err != nil {
		problems = append(problems, base.FieldError{Pointer: "#/host", Detail: "A branch or commit needs the ID of its code host."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	if input.Ref != "" {
		_, err = s.Queries.DismissCodeRef(c.Request.Context(), queries.DismissCodeRefParams{
			ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor,
			HostID: host, RepositoryID: input.RepositoryID, Kind: input.Kind, Ref: input.Ref,
		})
		if err != nil {
			base.ItemError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
		return
	}
	err = s.Tx(c.Request.Context(), func(tx pgx.Tx) error {
		return unlinkByHand(c.Request.Context(), tx, queries.DismissItemCodeLinkParams{
			ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor,
			Host: input.Host, RepositoryID: input.RepositoryID, Number: input.Number,
		})
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type CompleteWhenMergedInput struct {
	On *bool `json:"on,omitempty" check:"required"`
}

type LinkItemDevelopmentInput struct {
	URL string `json:"url,omitempty" check:"required,max=4000"`
}

// UnlinkItemDevelopmentInput names a link to take away. Host is empty for the host reached through an app; ref names a
// branch or commit.
type UnlinkItemDevelopmentInput struct {
	RepositoryID int64  `json:"repositoryId,omitempty"`
	Number       int64  `json:"number,omitempty"`
	Host         string `json:"host,omitempty" check:"max=100" doc:"The ID of a code host; left out for GitHub."`
	Kind         string `json:"kind,omitempty" check:"max=100"`
	Ref          string `json:"ref,omitempty" check:"max=4000"`
}

// ItemDevelopmentAnswer is the work on an item at every code host, as the caller's own accounts see it. Links and
// status are the host reached through an app's; every other host says its own in hosts. Links the caller may not open are only counted in hidden.
type ItemDevelopmentAnswer struct {
	Activity       []DevelopmentEvent        `json:"activity"`
	DoneWhenMerged *queries.ItemMergeRuleRow `json:"doneWhenMerged,omitempty"`
	Hidden         []HiddenLink              `json:"hidden"`
	Hosts          []CodeHostView            `json:"hosts"`
	Links          []DevelopmentLink         `json:"links"`
	SettingsPath   string                    `json:"settingsPath"`
	Status         string                    `json:"status" enum:"unavailable,unlinked,reconnect,ready"`
	Unverified     bool                      `json:"unverified"`
}

// BoardDevelopmentAnswer is the links of each card on the board, by item ID. Branches and commits are left out.
type BoardDevelopmentAnswer map[string][]DevelopmentLink

package codehosts

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"

	"kam/internal/contracts/codehost"
	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
	"kam/internal/core/items"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CodeHostWebhookPath takes messages from the webhooks that were added before each repository had its own (ATL-208),
// until kam has moved them. CodeHostRepositoryWebhookPath takes messages from one repository.
const (
	CodeHostWebhookPath           = "/api/webhooks/code/:host"
	CodeHostRepositoryWebhookPath = "/api/webhooks/code/:host/:repository"
)

// CodeHostRepositoryWebhook takes messages from the webhook of one repository that an admin connected. Each has its own
// secret, and a message about another repository is refused.
func (s Handlers) CodeHostRepositoryWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("repository"), 10, 64)
	if err != nil || id <= 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	s.codeHostWebhook(c, id)
}

// CodeHostWebhook takes messages signed with the secret of the host, only for repositories whose webhook was not moved.
func (s Handlers) CodeHostWebhook(c *gin.Context) { s.codeHostWebhook(c, 0) }

// errWrongHook means that a message came with a secret that is not the one of its repository.
var errWrongHook = errors.New("the message is about a repository that this webhook is not for")

// codeHostWebhook reads a message of the webhook of one repository, or with repo 0 one of the webhooks that share the
// secret of their host.
func (s Handlers) codeHostWebhook(c *gin.Context, repo int64) {
	id, err := uuid.Parse(c.Param("host"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	ctx := c.Request.Context()
	row, err := s.Queries.CodeHost(ctx, id)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			base.Problem(c, base.TooLarge, "")
		} else {
			base.Problem(c, base.BadRequest, "")
		}
		return
	}
	secret, err := s.IntegrationCipher.Open(nil, nil, row.EncryptedSecret, CodeHostSecretScope(row.ID))
	host, wrong := codehost.Open(row.Kind, row.Address, "")
	if err != nil || wrong != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	reject := func() {
		if err := s.Queries.RejectCodeHostEvent(ctx, row.ID); err != nil {
			log.Printf("Could not record a rejected code host event: %v", err)
		}
		base.Problem(c, base.Unauthorized, "")
	}
	if repo != 0 {
		secret = []byte(RepositorySecret(secret, repo))
	}
	event, err := host.Event(c.Request.Header, body, string(secret))
	if errors.Is(err, codehost.ErrSignature) || err == nil && repo != 0 && event.Repository.ID != repo {
		reject()
		return
	}
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var projects []string
	repeated := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if _, err := q.HoldCodeHost(ctx, row.ID); err != nil {
			return err
		}
		source, err := q.CodeHostRepository(ctx, queries.CodeHostRepositoryParams{HostID: row.ID, RepositoryID: event.Repository.ID})
		if err != nil {
			return err
		}
		if source.OwnSecret != (repo != 0) {
			return errWrongHook
		}
		if event.Delivery != "" {
			count, err := q.RecordCodeHostDelivery(ctx, queries.RecordCodeHostDeliveryParams{HostID: row.ID, Delivery: event.Delivery})
			if err != nil {
				return err
			}
			if repeated = count == 0; repeated {
				return nil
			}
		}
		projects, err = SaveCodeEvent(ctx, tx, row, event)
		return err
	})
	switch {
	case errors.Is(err, errWrongHook):
		reject()
		return
	case errors.Is(err, pgx.ErrNoRows):
		// Not connected, or not any more.
		c.Status(http.StatusNoContent)
		return
	case err != nil:
		log.Printf("Could not process a %s event of code host %s: %v", event.Name, row.ID, err)
		s.NoteError(ctx, "host:"+row.ID.String(), "Reading a message from the host", err)
		base.Problem(c, base.Internal, "")
		return
	case repeated:
		// Read before. The host sent it again, or someone else did.
		c.Status(http.StatusOK)
		return
	}
	for _, key := range projects {
		s.Announce(ctx, app.ProjectChannel{Key: key})
	}
	c.Status(http.StatusAccepted)
}

// viewCodeHosts asks each host which of the repositories the account of this person can open. What a host does not
// confirm stays hidden.
func (s Handlers) viewCodeHosts(c *gin.Context, wanted map[uuid.UUID][]CodeThing) ([]*CodeHostView, error) {
	ctx, person := c.Request.Context(), base.Me(c).ID
	hosts, err := s.Queries.CodeHosts(ctx)
	if err != nil || len(hosts) == 0 {
		return nil, err
	}
	accounts, err := s.Queries.CodeHostAccounts(ctx, person)
	if err != nil {
		return nil, err
	}
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	views := make([]*CodeHostView, len(hosts))
	var wait sync.WaitGroup
	for i, row := range hosts {
		view := &CodeHostView{ID: row.ID, Kind: row.Kind, Name: row.Name, Status: "unlinked"}
		views[i] = view
		for _, account := range accounts {
			if account.HostID != row.ID {
				continue
			}
			view.Status = "reconnect"
			token, err := s.IntegrationCipher.Open(nil, nil, account.EncryptedToken, CodeHostAccountScope(row.ID, person))
			if err != nil {
				continue
			}
			if view.Host, err = codehost.Open(row.Kind, row.Address, string(token)); err != nil {
				continue
			}
			view.Status = "ready"
			wait.Go(func() { view.Look(ctx, wanted[row.ID]) })
		}
	}
	wait.Wait()
	for _, view := range views {
		if view.Unverified {
			s.NoteError(c.Request.Context(), "host:"+view.ID.String(), "Checking what someone can open", errors.New("the host did not answer, or not in time"))
		}
	}
	return views, nil
}

// answerDevelopment adds the other hosts to what GitHub gave.
func (s Handlers) answerDevelopment(c *gin.Context, scope items.ItemDetailsParams, result *ItemDevelopmentAnswer) {
	ctx := c.Request.Context()
	rows, err := s.Queries.ItemCodeLinks(ctx, queries.ItemCodeLinksParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	events, err := s.Queries.ItemCodeActivity(ctx, queries.ItemCodeActivityParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	refs, err := s.Queries.ItemCodeRefs(ctx, queries.ItemCodeRefsParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	wanted := map[uuid.UUID][]CodeThing{}
	for _, one := range rows {
		wanted[one.HostID] = append(wanted[one.HostID], CodeThing{RepositoryID: one.RepositoryID, Number: one.Number, Kind: one.Kind})
	}
	for _, one := range events {
		wanted[one.HostID] = append(wanted[one.HostID], CodeThing{RepositoryID: one.RepositoryID, Number: one.Number, Kind: one.Kind})
	}
	for _, one := range refs {
		wanted[one.HostID] = append(wanted[one.HostID], CodeOf(one.RepositoryID))
	}
	views, err := s.viewCodeHosts(c, wanted)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if len(views) == 0 {
		c.JSON(http.StatusOK, result)
		return
	}
	links, hidden, activity := result.Links, result.Hidden, result.Activity
	for _, view := range views {
		for _, row := range rows {
			if row.HostID != view.ID {
				continue
			}
			if link, ok := view.Link(row.RepositoryID, row.Number, row.Kind, row.Title, row.State); ok {
				links = append(links, link)
			} else {
				hidden = append(hidden, HiddenLink{Host: view.ID.String(), Kind: row.Kind, Why: why(view.Status, view.Unverified)})
			}
		}
		for _, row := range events {
			path := view.Path(CodeThing{RepositoryID: row.RepositoryID, Number: row.Number, Kind: row.Kind})
			if row.HostID != view.ID || path == "" {
				continue
			}
			activity = append(activity, DevelopmentEvent{ListItemGitHubActivityRow: queries.ListItemGitHubActivityRow{ID: row.ID, At: row.At, Linked: row.Linked, Automatic: row.Automatic, Completed: row.Completed,
				RepositoryID: row.RepositoryID, Number: row.Number, Kind: row.Kind, Title: row.Title, Name: row.Name, Person: row.Person}, Kind: row.Kind, Repository: path, URL: view.Host.SubjectURL(path, row.Kind, row.Number), Host: view.ID.String()})
		}
		for i, row := range refs {
			if row.HostID != view.ID {
				continue
			}
			path := view.Path(CodeOf(row.RepositoryID))
			if path == "" {
				hidden = append(hidden, HiddenLink{Host: view.ID.String(), Kind: row.Kind, Why: why(view.Status, view.Unverified)})
				continue
			}
			address := view.Host.RefURL(path, row.Kind, row.Ref)
			links = append(links, DevelopmentLink{Host: view.ID.String(), RepositoryID: row.RepositoryID, Repository: path, Kind: row.Kind, Ref: row.Ref, Title: row.Title, State: "open", URL: address})
			// They have no history of their own, so the ID is only for the page.
			activity = append(activity, DevelopmentEvent{ListItemGitHubActivityRow: queries.ListItemGitHubActivityRow{ID: int64(-1 - i), At: row.At, Linked: true, Automatic: true,
				RepositoryID: row.RepositoryID, Kind: row.Kind, Title: row.Title, Name: view.Name}, Kind: row.Kind, Repository: path, URL: address, Host: view.ID.String(), Ref: row.Ref})
		}
	}
	ready := map[string]codehost.Reviewed{}
	for _, view := range views {
		if view.Status == "ready" && view.Host != nil {
			ready[view.ID.String()] = view.Host
		}
	}
	AddProgress(ctx, links, func(host string) codehost.Reviewed { return ready[host] })
	for _, view := range views {
		result.Hosts = append(result.Hosts, *view)
	}
	result.Links, result.Hidden, result.Activity = links, hidden, activity
	c.JSON(http.StatusOK, result)
}

// why says why a link is hidden from someone whose account has the given status at its host.
func why(status string, unverified bool) string {
	switch {
	case status != "ready":
		return status
	case unverified:
		return "unverified"
	}
	return "denied"
}

// answerBoardDevelopment adds the other hosts to the cards. Branches and commits are left to the item itself.
func (s Handlers) answerBoardDevelopment(c *gin.Context, result BoardDevelopmentAnswer) {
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
	views, err := s.viewCodeHosts(c, wanted)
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

// linkCodeHostSubject links what someone pasted, read with their own account.
func (s Handlers) linkCodeHostSubject(c *gin.Context, scope items.ItemDetailsParams, typed string) {
	ctx := c.Request.Context()
	hosts, err := s.Queries.CodeHosts(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	row := queries.CodeHost{}
	var path, kind string
	var number int64
	for _, one := range hosts {
		host, err := codehost.Open(one.Kind, one.Address, "")
		if err != nil {
			continue
		}
		var ok bool
		if path, kind, number, ok = host.ParseURL(typed); ok {
			row.ID, row.Kind, row.Address = one.ID, one.Kind, one.Address
			break
		}
	}
	if row.ID == uuid.Nil {
		base.Refuse(c, base.FieldError{Pointer: "#/url", Detail: "Use the address of an issue, pull request, branch or commit at a connected code host."})
		return
	}
	if _, err := s.Queries.CanWriteItem(ctx, queries.CanWriteItemParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor}); err != nil {
		base.ItemError(c, err)
		return
	}
	accounts, err := s.Queries.CodeHostAccounts(ctx, scope.Actor)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	var host codehost.Host
	for _, account := range accounts {
		if account.HostID != row.ID {
			continue
		}
		if token, err := s.IntegrationCipher.Open(nil, nil, account.EncryptedToken, CodeHostAccountScope(row.ID, scope.Actor)); err == nil {
			host, _ = codehost.Open(row.Kind, row.Address, string(token))
		}
	}
	if host == nil {
		base.Problem(c, base.Conflict, "")
		return
	}
	asking, cancel := CodeHostContext(ctx)
	defer cancel()
	source, subject, err := host.Subject(asking, path, kind, number)
	switch {
	case errors.Is(err, codehost.ErrSignIn):
		base.Problem(c, base.Conflict, "")
		return
	case errors.Is(err, codehost.ErrHidden):
		base.Problem(c, base.Invalid, "")
		return
	case err != nil:
		s.NoteError(ctx, "host:"+row.ID.String(), "Looking up a link", err)
		base.Problem(c, base.Upstream, "")
		return
	}
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if _, err := q.HoldCodeHost(ctx, row.ID); err != nil {
			return err
		}
		if _, err := SaveCodeSubject(ctx, q, row, source.ID, subject); err != nil {
			return err
		}
		return linkByHand(ctx, tx, queries.SaveItemGitHubLinkParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor,
			Host: row.ID.String(), RepositoryID: source.ID, Number: number})
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

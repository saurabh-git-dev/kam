package wiki

import (
	"errors"
	"strings"

	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/wiki/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) WikiIndex(c *gin.Context) {
	p := base.Me(c)
	pages, err := s.Queries.WikiIndex(c.Request.Context(), p.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	// Empty for people who cannot edit the wiki.
	deleted, err := s.Queries.DeletedWikiPages(c.Request.Context(), p.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	people, err := s.Queries.WikiPeople(c.Request.Context(), p.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.JSON(200, WikiIndexAnswer{People: people, Pages: pages, Deleted: deleted, CanEdit: access.Can(p.Permissions, "wiki.write"), CanManage: access.Can(p.Permissions, "wiki.manage"), FilesEnabled: s.Attachments != nil})
}

func (s Handlers) WikiPage(c *gin.Context) {
	p := base.Me(c)
	id, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	page, err := s.Queries.WikiPage(c.Request.Context(), queries.WikiPageParams{PersonID: p.ID, ID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	writers, err := s.Queries.WikiWriters(c.Request.Context(), queries.WikiWritersParams{Actor: p.ID, PageID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	names := []string{}
	for _, one := range writers {
		names = append(names, one.Name)
	}
	draft, err := s.Queries.WikiDraftWaiting(c.Request.Context(), queries.WikiDraftWaitingParams{Actor: p.ID, PageID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, WikiPageAnswer{page, names, draft})
}

// WikiTextLimit is far above any real page. It only stops a huge paste from freezing the editor. The check tag on
// SaveWikiPageInput.Body says the same number.
const WikiTextLimit = 500_000

func (s Handlers) SaveWikiPage(c *gin.Context) {
	p := base.Me(c)
	if !access.Can(p.Permissions, "wiki.write") {
		base.Problem(c, base.Forbidden, "")
		return
	}
	if page := c.Param("page"); page != "" && uuid.Validate(page) != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input SaveWikiPageInput
	problems, ok := base.Read(c, &input, 4<<20)
	if !ok {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		problems = append(problems, base.FieldError{Pointer: "#/title", Detail: "Give the page a title."})
	}
	if c.Param("page") != "" && input.Revision < 1 {
		problems = append(problems, base.FieldError{Pointer: "#/revision", Detail: "Give the revision that was edited."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	var at files.Place
	_ = at.Page.Scan(c.Param("page"))
	if input.Body, ok = s.TakeFiles(c, p.ID, at, input.Body); !ok {
		return
	}
	var id uuid.UUID
	var err error
	if c.Param("page") == "" {
		id, err = s.Queries.CreateWikiPage(c.Request.Context(), queries.CreateWikiPageParams{PersonID: p.ID, ParentID: input.ParentID, Private: input.Private, Title: input.Title, Body: input.Body})
	} else {
		id, err = uuid.Parse(c.Param("page"))
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		ctx, page := c.Request.Context(), id
		err = s.Tx(ctx, func(tx pgx.Tx) error {
			q := s.Queries.WithTx(tx)
			if id, err = q.EditWikiPage(ctx, queries.EditWikiPageParams{PersonID: p.ID, ID: page, Revision: input.Revision, Title: input.Title, Body: input.Body}); err != nil || !input.Draft.Valid {
				return err
			}
			return publishWikiDraft(ctx, q, page, p.ID, input.Draft.UUID, input.Step, input.Revision+1)
		})
		if err == nil {
			s.Announce(ctx, wikiChannel(page))
		}
		if errors.Is(err, pgx.ErrNoRows) {
			// Someone else changed the page, deleted it or made it private.
			if _, err := s.Queries.WikiPage(c.Request.Context(), queries.WikiPageParams{PersonID: p.ID, ID: uuid.MustParse(c.Param("page"))}); err != nil {
				base.ItemError(c, err)
				return
			}
			base.Problem(c, base.Conflict, "")
			return
		}
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if c.Param("page") == "" {
		base.Created(c, "/api/v1/wiki/"+id.String(), SaveWikiPageAnswer{ID: id})
		return
	}
	c.JSON(200, SaveWikiPageAnswer{ID: id})
}

// DeleteWikiPage hides a page. Its text and files stay, so it can be restored.
func (s Handlers) DeleteWikiPage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	ctx, actor := c.Request.Context(), base.Me(c).ID
	deleted := int64(0)
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if _, err := q.LockWikiPage(ctx, queries.LockWikiPageParams{Actor: actor, ID: id}); err != nil {
			return err
		}
		deleted, err = q.DeleteWikiPage(ctx, queries.DeleteWikiPageParams{Actor: actor, ID: id})
		return err
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if deleted == 0 {
		base.Problem(c, base.Conflict, "This page has pages under it. Delete those first.")
		return
	}
	c.Status(204)
}

func (s Handlers) RestoreWikiPage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	restored, err := s.Queries.RestoreWikiPage(c.Request.Context(), queries.RestoreWikiPageParams{Actor: base.Me(c).ID, ID: id})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if restored == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(204)
}

// errOthersPages stops a move that would take pages away from the people who made them.
var errOthersPages = errors.New("others made some of these pages")

// MoveWikiPage puts a page, and the pages under it, somewhere else in the list: under another page, or at the top of the
// shared or the private pages.
func (s Handlers) MoveWikiPage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("page"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var input MoveWikiPageInput
	if !base.BindText(c, &input) {
		return
	}
	p := base.Me(c)
	ctx := c.Request.Context()
	under := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.LockWikiMoves(ctx); err != nil {
			return err
		}
		if input.ParentID.Valid {
			if under, err = q.WikiPageIsUnder(ctx, queries.WikiPageIsUnderParams{ID: input.ParentID.Bytes, ParentID: id}); err != nil || under {
				return err
			}
		}
		before, err := q.WikiPage(ctx, queries.WikiPageParams{PersonID: p.ID, ID: id})
		if err != nil {
			return err
		}
		moved, err := q.MoveWikiPage(ctx, queries.MoveWikiPageParams{Actor: p.ID, ID: id, ParentID: input.ParentID, Private: input.Private})
		if err != nil {
			return err
		}
		mine := moved.Mine
		for {
			pages, err := q.MoveWikiPagesUnder(ctx, p.ID)
			if err != nil {
				return err
			}
			if len(pages) == 0 {
				break
			}
			for _, one := range pages {
				mine = mine && one
			}
		}
		if moved.Private && !before.Private && !mine && !moved.ByManager {
			return errOthersPages
		}
		return nil
	})
	if errors.Is(err, errOthersPages) {
		base.Problem(c, base.Forbidden, "Someone else made this page or a page under it. Only someone who manages the wiki can move it to Private.")
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if under {
		base.Problem(c, base.Conflict, "A page can’t be under itself.")
		return
	}
	c.Status(204)
}

// SaveWikiPageInput is what SaveWikiPage reads.
type SaveWikiPageInput struct {
	Title    string      `json:"title" check:"required,max=200"`
	Body     string      `json:"body,omitempty" check:"max=500000"`
	Revision int32       `json:"revision,omitempty"`
	ParentID pgtype.UUID `json:"parentId,omitzero"`
	// Only for a new page at the top level. Under another page it is like that one.
	Private bool `json:"private,omitempty"`
	// The shared draft that this text comes from, and its last step that is in the text.
	Draft uuid.NullUUID `json:"draft,omitzero"`
	Step  int64         `json:"step,omitempty"`
}

// MoveWikiPageInput is what MoveWikiPage reads.
type MoveWikiPageInput struct {
	ParentID pgtype.UUID `json:"parentId,omitzero"`
	Private  bool        `json:"private,omitempty"`
}

// WikiIndexAnswer is what WikiIndex answers.
type WikiIndexAnswer struct {
	People       []queries.WikiPeopleRow       `json:"people"`
	Pages        []queries.WikiIndexRow        `json:"pages"`
	Deleted      []queries.DeletedWikiPagesRow `json:"deleted"`
	CanEdit      bool                          `json:"canEdit"`
	CanManage    bool                          `json:"canManage"`
	FilesEnabled bool                          `json:"filesEnabled"`
}

// SaveWikiPageAnswer is what SaveWikiPage answers.
type SaveWikiPageAnswer struct {
	ID uuid.UUID `json:"id"`
}

// WikiPageAnswer is a page, who wrote it, and whether a shared draft of it is open.
type WikiPageAnswer struct {
	queries.WikiPageRow
	Writers []string `json:"writers" doc:"Others who have this page open for writing."`
	Draft   bool     `json:"draft" doc:"There is a shared draft that is not published yet."`
}

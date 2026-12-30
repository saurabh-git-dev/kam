package database

import (
	"errors"
	"os"
	"testing"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/externalconversations"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// externalConversationTest is an empty database with a project, its item and three people: the owner, who may edit it, a
// viewer, who may read it, and a stranger, who may do neither.
type externalConversationTest struct {
	t                       *testing.T
	db                      *pgxpool.Pool
	s                       *app.App
	item                    uuid.UUID
	owner, viewer, stranger uuid.UUID
	project                 uuid.UUID
	place                   host.ConversationPlace
	links                   host.ExternalConversations
	// as gives the links bound to a person.
	as func(person uuid.UUID) host.ActingExternalConversations
}

func newExternalConversationTest(t *testing.T, database string) externalConversationTest {
	dsn := os.Getenv("KAM_TEST_" + database + "_DATABASE_URL")
	if dsn == "" {
		t.Skipf("set KAM_TEST_%s_DATABASE_URL to an empty test database", database)
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	c := externalConversationTest{t: t, db: db, s: &app.App{DB: db}, item: uuid.New(), owner: uuid.New(), viewer: uuid.New(), stranger: uuid.New(),
		place: host.ConversationPlace{Channel: "C1", Thread: "100.1"}}
	c.exec("WITH x(id,email,name) AS (VALUES ($1::uuid,'owner@example.test','Casey'),($2,'viewer@example.test','Jordan'),($3,'stranger@example.test','Robin')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,'member' FROM x", c.owner, c.viewer, c.stranger)
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: c.owner})
	if err != nil {
		t.Fatal(err)
	}
	c.project = project.ID
	c.exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'viewer')", c.project, c.viewer)
	c.exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", c.item, c.project, c.owner)
	c.links = externalconversations.NewService(c.s).For("chatkind")
	c.as = func(person uuid.UUID) host.ActingExternalConversations {
		return externalconversations.NewService(c.s).ActingFor("chatkind", person)
	}
	return c
}

func (c externalConversationTest) exec(sql string, args ...any) {
	c.t.Helper()
	if _, err := c.db.Exec(c.t.Context(), sql, args...); err != nil {
		c.t.Fatal(err)
	}
}

func (c externalConversationTest) count(sql string, args ...any) int {
	c.t.Helper()
	var n int
	if err := c.db.QueryRow(c.t.Context(), sql, args...).Scan(&n); err != nil {
		c.t.Fatal(err)
	}
	return n
}

// change records a change of the item by its owner, as a change in kam or an import would.
func (c externalConversationTest) change(field, via string) int64 {
	c.t.Helper()
	var id int64
	if err := c.db.QueryRow(c.t.Context(), "INSERT INTO item_activities(item_id,actor,field,new_value,via) VALUES ($1,$2,$3,'x',$4) RETURNING id", c.item, c.owner, field, via).Scan(&id); err != nil {
		c.t.Fatal(err)
	}
	return id
}

func (c externalConversationTest) waiting() int {
	c.t.Helper()
	return c.count("SELECT count(*) FROM external_conversation_posts WHERE sent_at IS NULL")
}

func (c externalConversationTest) link() int64 {
	c.t.Helper()
	links, err := c.as(c.owner).Links(c.t.Context(), "TST", c.item)
	if err != nil || len(links) != 1 {
		c.t.Fatalf("want one link: %v %+v", err, links)
	}
	return links[0].ID
}

func TestExternalConversations(t *testing.T) {
	c := newExternalConversationTest(t, "EXTERNAL_CONVERSATION")
	ctx := t.Context()
	links := c.links

	// Only who may edit the item links it.
	if linked, err := c.as(c.viewer).Link(ctx, nil, c.item, c.place, true); err != nil || linked {
		t.Fatalf("a viewer may not link: %v %v", linked, err)
	}
	if c.count("SELECT count(*) FROM external_conversation_objects") != 0 {
		t.Fatal("a refused link leaves no conversation behind")
	}
	if linked, err := c.as(c.owner).Link(ctx, nil, c.item, c.place, false); err != nil || !linked {
		t.Fatalf("the owner links: %v %v", linked, err)
	}
	link := c.link()

	// Who may read the item sees the link; nobody else does.
	for person, want := range map[uuid.UUID]int{c.owner: 1, c.viewer: 1, c.stranger: 0} {
		found, err := c.as(person).LinkedItems(ctx, nil, c.place)
		if err != nil || len(found) != want {
			t.Fatalf("%d linked items for %s, want %d: %v", len(found), person, want, err)
		}
		listed, err := c.as(person).Links(ctx, "TST", c.item)
		if err != nil || len(listed) != want {
			t.Fatalf("%d links for %s, want %d: %v", len(listed), person, want, err)
		}
	}
	if listed, _ := c.as(c.owner).Links(ctx, "OTHER", c.item); len(listed) != 0 {
		t.Fatal("the links of an item are read under its own project")
	}
	if listed, _ := externalconversations.NewService(c.s).ActingFor("otherkind", c.owner).Links(ctx, "TST", c.item); len(listed) != 0 {
		t.Fatal("a provider sees only its own conversations")
	}

	// With updates off, nothing waits.
	c.change("state", "")
	if c.waiting() != 0 {
		t.Fatal("updates are off")
	}
	if err := c.as(c.viewer).SetUpdates(ctx, "TST", c.item, link, true); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not turn updates on: %v", err)
	}
	if err := c.as(c.owner).SetUpdates(ctx, "TST", c.item, link, true); err != nil {
		t.Fatal(err)
	}
	// A state or assignee change waits for the conversation; other fields and imports do not.
	c.change("state", "")
	c.change("assignee", "")
	c.change("priority", "")
	c.change("state", "import")
	if c.waiting() != 2 {
		t.Fatalf("want the state and assignee changes waiting, got %d", c.waiting())
	}
	// Linking again without updates keeps them on.
	if _, err := c.as(c.owner).Link(ctx, nil, c.item, c.place, false); err != nil {
		t.Fatal(err)
	}
	if listed, _ := c.as(c.owner).Links(ctx, "TST", c.item); len(listed) != 1 || !listed[0].Updates {
		t.Fatalf("linking again keeps updates on: %+v", listed)
	}

	// A comment is shared once per conversation, by who may edit the item.
	var comment int64
	if err := c.db.QueryRow(ctx, addComment, c.item, c.owner, "A note").Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if shared, err := c.as(c.viewer).Share(ctx, "TST", c.item, link, comment); err != nil || shared {
		t.Fatalf("a viewer may not share: %v %v", shared, err)
	}
	if shared, err := c.as(c.owner).Share(ctx, "TST", c.item, link, comment); err != nil || !shared {
		t.Fatalf("the owner shares: %v %v", shared, err)
	}
	if shared, err := c.as(c.owner).Share(ctx, "TST", c.item, link, comment); err != nil || shared {
		t.Fatalf("a comment is shared once: %v %v", shared, err)
	}
	if listed, _ := c.as(c.viewer).Links(ctx, "TST", c.item); len(listed) != 1 || len(listed[0].Shared) != 1 || listed[0].Shared[0] != comment {
		t.Fatalf("the link says which comments were shared: %+v", listed)
	}

	// Turning updates off drops the changes that wait, and keeps the shared comment.
	if err := c.as(c.owner).SetUpdates(ctx, "TST", c.item, link, false); err != nil {
		t.Fatal(err)
	}
	if c.waiting() != 1 || c.count("SELECT count(*) FROM external_conversation_posts WHERE shared_by IS NOT NULL") != 1 {
		t.Fatalf("only the shared comment waits, got %d", c.waiting())
	}

	if place, err := c.as(c.viewer).WritableLink(ctx, "TST", c.item, link); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not post: %v %+v", err, place)
	}
	if place, err := c.as(c.owner).WritableLink(ctx, "TST", c.item, link); err != nil || place != c.place {
		t.Fatalf("the owner may post: %v %+v", err, place)
	}

	// Unlinking needs edit access, and takes the waiting posts along.
	if removed, err := c.as(c.viewer).Unlink(ctx, nil, c.item, c.place); err != nil || removed {
		t.Fatalf("a viewer may not unlink: %v %v", removed, err)
	}
	if removed, err := c.as(c.owner).Unlink(ctx, nil, c.item, c.place); err != nil || !removed {
		t.Fatalf("the owner unlinks: %v %v", removed, err)
	}
	if c.count("SELECT count(*) FROM external_conversation_posts") != 0 {
		t.Fatal("the posts of a link go with it")
	}

	// Clearing a provider forgets its conversations and nobody else's.
	if _, err := c.as(c.owner).Link(ctx, nil, c.item, c.place, true); err != nil {
		t.Fatal(err)
	}
	other := externalconversations.NewService(c.s).ActingFor("otherkind", c.owner)
	if _, err := other.Link(ctx, nil, c.item, c.place, true); err != nil {
		t.Fatal(err)
	}
	if err := links.Clear(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if c.count("SELECT count(*) FROM external_conversation_objects WHERE provider='chatkind'") != 0 || c.count("SELECT count(*) FROM item_external_conversation_links") != 1 {
		t.Fatal("clearing forgets only the provider's conversations")
	}
}

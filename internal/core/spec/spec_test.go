package spec

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type note struct {
	ID       uuid.UUID          `json:"id"`
	Title    string             `json:"title"`
	Due      pgtype.Date        `json:"due"`
	Done     *time.Time         `json:"done"`
	Priority string             `json:"priority" enum:"high,low"`
	Labels   []string           `json:"labels"`
	Email    string             `json:"email,omitempty" format:"email"`
	Seen     pgtype.Timestamptz `json:"seen"`
}

type page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}

type newNote struct {
	Title string `json:"title"`
}

type search struct {
	Words string `json:"q,omitempty"`
}

func TestSpec(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	registry := &Registry{}
	root := New(engine, registry)
	private := root.Group("/api").Private()
	answer := `{"id":"5f0c7d2e-8a37-4d8b-9a54-6f1b3c2d1e00","title":"A","due":"2027-01-02","done":null,"priority":"high","labels":[],"seen":null}`
	private.GET("/notes/:note", func(c *gin.Context) { c.Data(200, "application/json", []byte(answer)) }).Returns(200, note{}).Problems(404)
	private.GET("/notes", func(c *gin.Context) {
		c.Data(200, "application/json", []byte(`{"items":[`+answer+`],"next":""}`))
	}).Returns(200, page[note]{}).Query(search{})
	private.POST("/notes", func(c *gin.Context) { c.Data(201, "application/json", []byte(`{"id":"x","title":"A","extra":1}`)) }).
		Reads(newNote{}).Returns(201, note{})
	private.POST("/notes/:note/remove", func(c *gin.Context) { c.Status(204) }).Returns(204, nil)
	private.GET("/undeclared", func(c *gin.Context) {})

	document := registry.Document(ProblemCodes{"not_found"})
	if problems := Lint(roundTrip(t, document)); len(problems) > 0 {
		t.Fatal(problems)
	}
	text, _ := json.Marshal(document)
	for _, want := range []string{`"PageOfNote"`, `"format":"date"`, `"enum":["high","low"]`, `"name":"q"`, `"operationId":"testSpec2"`,
		`"type":["string","null"]`, `"404":{"$ref":"#/components/responses/Problem"}`, `"401"`} {
		if !strings.Contains(string(text), want) {
			t.Errorf("document lacks %s", want)
		}
	}

	Checking = true
	defer func() { Checking = false }()
	reg := &Registry{Codes: ProblemCodes{"not_found"}}
	router := gin.New()
	router.Use(reg.Check())
	group := New(router, reg).Group("/api")
	group.GET("/notes/:note", func(c *gin.Context) { c.Data(200, "application/json", []byte(answer)) }).Returns(200, note{})
	group.POST("/notes", func(c *gin.Context) { c.Data(201, "application/json", []byte(`{"id":"x","title":"A","extra":1}`)) }).Returns(201, note{})
	group.POST("/gone", func(c *gin.Context) { c.Data(200, "application/json", []byte(`{}`)) }).Returns(204, nil)
	for _, path := range []string{"GET /api/notes/1", "POST /api/notes", "POST /api/gone"} {
		method, url, _ := strings.Cut(path, " ")
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, url, nil))
	}
	got := strings.Join(Mismatches(), "\n")
	for _, want := range []string{`POST /api/notes → 201 #: has extra, which is not described`, `"x" is not a uuid`, `#: lacks due`,
		`POST /api/gone → 200 is not declared (declared [204])`} {
		if !strings.Contains(got, want) {
			t.Errorf("mismatches lack %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "GET /api/notes/:note") {
		t.Errorf("a fitting answer was refused:\n%s", got)
	}
}

func roundTrip(t *testing.T, document Schema) Schema {
	text, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	var out Schema
	if err := json.Unmarshal(text, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

package imports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// jiraSprintSchema is the custom field type of the sprint field that Jira Software adds.
const jiraSprintSchema = "com.pyxis.greenhopper.jira:gh-sprint"

// jiraPageSize is how many issues or comments one call asks for.
const jiraPageSize = 100

// jira reads the issues of one Jira Cloud project through the REST API v3.
type jira struct {
	// base is the site without a trailing slash, such as https://acme.atlassian.net. Tests point it at a local server.
	base    string
	email   string
	token   string
	project string
	o       Options
}

// NewJira reads the project with the key projectKey on a Jira Cloud site, such as acme.atlassian.net. It signs in
// with an email address and an API token of that site.
func NewJira(site, email, token, projectKey string, o Options) Source {
	return &jira{
		base:    jiraBase(site),
		email:   strings.TrimSpace(email),
		token:   strings.TrimSpace(token),
		project: strings.ToUpper(strings.TrimSpace(projectKey)),
		o:       o,
	}
}

// jiraBase turns what someone typed as the site into an https address without a path.
func jiraBase(site string) string {
	s := strings.TrimSpace(site)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "https://" + strings.Trim(strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://"), "/")
	}
	return "https://" + strings.ToLower(u.Host)
}

func (j *jira) Name() string { return "jira" }

func (j *jira) Fetch(ctx context.Context, found func(int)) (Batch, error) {
	b := Batch{Site: j.site(), Label: "Jira " + j.project}

	sprintField, err := j.sprintField(ctx)
	if err != nil {
		return Batch{}, err
	}

	fields := "summary,description,status,priority,labels,assignee,duedate,parent,fixVersions,created,comment,issuetype"
	if sprintField != "" {
		fields += "," + sprintField
	}
	q := url.Values{}
	q.Set("jql", j.jql())
	q.Set("maxResults", strconv.Itoa(jiraPageSize))
	q.Set("fields", fields)

	token := ""
	for {
		if err := ctx.Err(); err != nil {
			return Batch{}, err
		}
		if token != "" {
			q.Set("nextPageToken", token)
		}
		var page jiraSearchPage
		if err := j.get(ctx, "/rest/api/3/search/jql", q, &page, true); err != nil {
			return Batch{}, err
		}
		for _, raw := range page.Issues {
			item, err := j.item(ctx, raw, sprintField)
			if err != nil {
				return Batch{}, err
			}
			b.Items = append(b.Items, item)
		}
		if found != nil {
			found(len(b.Items))
		}
		if page.IsLast || page.NextPageToken == "" || page.NextPageToken == token {
			break
		}
		token = page.NextPageToken
	}
	return b, nil
}

// site is the host of the Jira site, which tells two sites with the same project keys apart.
func (j *jira) site() string {
	u, err := url.Parse(j.base)
	if err != nil {
		return strings.ToLower(j.base)
	}
	return strings.ToLower(u.Host)
}

// jql asks for the project's issues, oldest first.
func (j *jira) jql() string {
	key := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(j.project)
	q := `project="` + key + `"`
	if j.o.OnlyOpen {
		q += " AND statusCategory != Done"
	}
	return q + " ORDER BY created ASC"
}

// sprintField finds the id of the sprint field, or "" when the site has none.
func (j *jira) sprintField(ctx context.Context) (string, error) {
	var fields []struct {
		ID     string `json:"id"`
		Schema struct {
			Custom string `json:"custom"`
		} `json:"schema"`
	}
	if err := j.get(ctx, "/rest/api/3/field", nil, &fields, false); err != nil {
		return "", err
	}
	for _, f := range fields {
		if f.Schema.Custom == jiraSprintSchema {
			return f.ID, nil
		}
	}
	return "", nil
}

type jiraSearchPage struct {
	Issues        []json.RawMessage `json:"issues"`
	NextPageToken string            `json:"nextPageToken"`
	IsLast        bool              `json:"isLast"`
}

type jiraUser struct {
	DisplayName  string `json:"displayName"`
	EmailAddress string `json:"emailAddress"`
}

func (u *jiraUser) person() Person {
	if u == nil {
		return Person{}
	}
	return Person{Name: u.DisplayName, Email: u.EmailAddress}
}

type jiraComment struct {
	ID      string          `json:"id"`
	Author  *jiraUser       `json:"author"`
	Created string          `json:"created"`
	Body    json.RawMessage `json:"body"`
}

type jiraComments struct {
	Comments []jiraComment `json:"comments"`
	Total    int           `json:"total"`
}

type jiraIssue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string          `json:"summary"`
		Description json.RawMessage `json:"description"`
		Status      *struct {
			Name           string `json:"name"`
			StatusCategory struct {
				Key string `json:"key"`
			} `json:"statusCategory"`
		} `json:"status"`
		Priority *struct {
			Name string `json:"name"`
		} `json:"priority"`
		Labels   []string  `json:"labels"`
		Assignee *jiraUser `json:"assignee"`
		DueDate  string    `json:"duedate"`
		Parent   *struct {
			Key string `json:"key"`
		} `json:"parent"`
		FixVersions []struct {
			Name string `json:"name"`
		} `json:"fixVersions"`
		Created string        `json:"created"`
		Comment *jiraComments `json:"comment"`
	} `json:"fields"`
}

type jiraSprint struct {
	Name      string `json:"name"`
	State     string `json:"state"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

// item turns one issue of a search page into an Item, and reads the rest of its comments when the page has only some.
func (j *jira) item(ctx context.Context, raw json.RawMessage, sprintField string) (Item, error) {
	var is jiraIssue
	if err := json.Unmarshal(raw, &is); err != nil {
		return Item{}, fmt.Errorf("Jira sent an issue that could not be read: %w", err)
	}
	f := is.Fields
	it := Item{
		Key:         is.Key,
		URL:         j.base + "/browse/" + is.Key,
		Title:       f.Summary,
		Description: adfToMarkdown(f.Description),
		Labels:      f.Labels,
		DueDate:     jiraDate(f.DueDate),
		CreatedAt:   jiraTime(f.Created),
		Priority:    "none",
	}
	if f.Status != nil {
		it.Status = Status{Name: f.Status.Name, Kind: jiraStatusKind(f.Status.StatusCategory.Key, f.Status.Name)}
	}
	if f.Priority != nil {
		it.Priority = jiraPriority(f.Priority.Name)
	}
	if f.Assignee != nil {
		it.Assignees = []Person{f.Assignee.person()}
	}
	if f.Parent != nil {
		it.ParentKey = f.Parent.Key
	}
	if len(f.FixVersions) > 0 {
		it.Module = f.FixVersions[0].Name
	}
	if sprintField != "" {
		var all map[string]json.RawMessage
		if err := json.Unmarshal(raw, &struct {
			Fields *map[string]json.RawMessage `json:"fields"`
		}{&all}); err == nil {
			it.Cycle = jiraCycle(all[sprintField])
		}
	}
	if !j.o.NoComments && f.Comment != nil {
		comments := f.Comment.Comments
		if f.Comment.Total > len(comments) {
			more, err := j.moreComments(ctx, is.Key, len(comments), f.Comment.Total)
			if err != nil {
				return Item{}, err
			}
			comments = append(comments, more...)
		}
		for _, c := range comments {
			it.Comments = append(it.Comments, Comment{
				ID:     c.ID,
				Author: c.Author.person(),
				At:     jiraTime(c.Created),
				Body:   adfToMarkdown(c.Body),
			})
		}
	}
	return it, nil
}

// moreComments reads the comments of an issue from startAt on, page by page.
func (j *jira) moreComments(ctx context.Context, key string, startAt, total int) ([]jiraComment, error) {
	var out []jiraComment
	for startAt < total {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		q := url.Values{}
		q.Set("startAt", strconv.Itoa(startAt))
		q.Set("maxResults", strconv.Itoa(jiraPageSize))
		var page jiraComments
		if err := j.get(ctx, "/rest/api/3/issue/"+url.PathEscape(key)+"/comment", q, &page, false); err != nil {
			return nil, err
		}
		if len(page.Comments) == 0 {
			break
		}
		out = append(out, page.Comments...)
		startAt += len(page.Comments)
		if page.Total > 0 {
			total = page.Total
		}
	}
	return out, nil
}

// jiraCycle picks the sprint of an issue: the active one, else the one that started last.
func jiraCycle(raw json.RawMessage) *Plan {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var sprints []jiraSprint
	if err := json.Unmarshal(raw, &sprints); err != nil || len(sprints) == 0 {
		return nil
	}
	pick := -1
	for i, s := range sprints {
		if strings.EqualFold(s.State, "active") {
			pick = i
			break
		}
	}
	if pick < 0 {
		pick = len(sprints) - 1
		latest := time.Time{}
		for i, s := range sprints {
			if t := jiraTime(s.StartDate); !t.IsZero() && t.After(latest) {
				latest, pick = t, i
			}
		}
	}
	s := sprints[pick]
	return &Plan{Name: s.Name, StartsOn: jiraDate(s.StartDate), EndsOn: jiraDate(s.EndDate)}
}

// jiraCancelled matches the names teams give a done status that means the work was dropped.
var jiraCancelled = regexp.MustCompile(`(?i)won['’]?t\s*(do|fix)|cancel+ed|declined|duplicate`)

// jiraStatusKind maps a status category, and for done the status name, to an kam state group.
func jiraStatusKind(category, name string) string {
	switch strings.ToLower(category) {
	case "new":
		return "unstarted"
	case "indeterminate":
		return "started"
	case "done":
		if jiraCancelled.MatchString(name) {
			return "cancelled"
		}
		return "completed"
	}
	return ""
}

// jiraPriority maps the names of Jira's default and older priority schemes to an kam priority.
func jiraPriority(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "highest", "blocker", "critical":
		return "urgent"
	case "high", "major":
		return "high"
	case "medium":
		return "medium"
	case "low", "lowest", "minor", "trivial":
		return "low"
	}
	return "none"
}

// jiraTimeLayouts are the ways Jira writes a time.
var jiraTimeLayouts = []string{
	"2006-01-02T15:04:05.000-0700",
	"2006-01-02T15:04:05-0700",
	time.RFC3339Nano,
	"2006-01-02",
}

// jiraTime reads a time as Jira writes it, or gives the zero time.
func jiraTime(s string) time.Time {
	for _, layout := range jiraTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// jiraDate gives the YYYY-MM-DD part of a Jira date or time, or "".
func jiraDate(s string) string {
	if len(s) < 10 {
		return ""
	}
	if _, err := time.Parse("2006-01-02", s[:10]); err != nil {
		return ""
	}
	return s[:10]
}

// get calls the Jira API and reads the JSON answer into out. projectCall says that a 400 or 404 means the project
// is unknown.
func (j *jira) get(ctx context.Context, path string, q url.Values, out any, projectCall bool) error {
	u := j.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("could not reach Jira at %s", j.base)
	}
	req.SetBasicAuth(j.email, j.token)
	req.Header.Set("Accept", "application/json")
	hc := j.o.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	res, err := hc.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if ue, ok := errors.AsType[*url.Error](err); ok {
			err = ue.Err
		}
		return fmt.Errorf("could not reach Jira at %s: %v", j.base, err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return fmt.Errorf("Jira refused the email and API token. Check them and that they can browse project %s.", j.project)
	case res.StatusCode == http.StatusTooManyRequests:
		return errors.New("Jira asks to wait; try again in a few minutes.")
	case projectCall && (res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusBadRequest):
		return fmt.Errorf("Jira has no project %s that this account can browse.", j.project)
	case res.StatusCode < 200 || res.StatusCode > 299:
		return fmt.Errorf("Jira answered %d for %s.", res.StatusCode, path)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<20)).Decode(out); err != nil {
		return fmt.Errorf("Jira sent an answer for %s that could not be read.", path)
	}
	return nil
}

package imports

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kam/internal/platform/product"
)

// linear reads the issues of one Linear team through Linear's GraphQL API.
type linear struct {
	api  string
	key  string
	team string
	o    Options
}

// NewLinear reads the issues of the Linear team with the key teamKey, such as ENG. apiKey is a personal API key.
func NewLinear(apiKey, teamKey string, o Options) Source {
	return &linear{api: "https://api.linear.app/graphql", key: apiKey, team: strings.TrimSpace(teamKey), o: o}
}

func (l *linear) Name() string { return "linear" }

const linearTeamQuery = `query Team($key: String!) {
  teams(filter: {key: {eq: $key}}) { nodes { id key name } }
}`

const linearIssueFields = `id identifier url title description priority dueDate createdAt
  state { name type }
  labels(first: 100) { nodes { name } }
  assignee { name email }
  parent { identifier }
  cycle { name number startsAt endsAt }
  project { name }`

const linearComments = `comments(first: 50, after: $after) {
  nodes { id body createdAt user { name email } }
  pageInfo { hasNextPage endCursor }
}`

const linearIssuesQuery = `query Issues($team: String!, $after: String) {
  team(id: $team) {
    issues(first: 50, after: $after) {
      nodes { ` + linearIssueFields + `
        comments(first: 50) { nodes { id body createdAt user { name email } } pageInfo { hasNextPage endCursor } }
      }
      pageInfo { hasNextPage endCursor }
    }
  }
}`

const linearIssuesNoCommentsQuery = `query Issues($team: String!, $after: String) {
  team(id: $team) {
    issues(first: 50, after: $after) {
      nodes { ` + linearIssueFields + ` }
      pageInfo { hasNextPage endCursor }
    }
  }
}`

const linearCommentsQuery = `query Comments($issue: String!, $after: String) {
  issue(id: $issue) { ` + linearComments + ` }
}`

type linearPage struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type linearPerson struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type linearComment struct {
	ID        string        `json:"id"`
	Body      string        `json:"body"`
	CreatedAt time.Time     `json:"createdAt"`
	User      *linearPerson `json:"user"`
}

type linearCommentList struct {
	Nodes    []linearComment `json:"nodes"`
	PageInfo linearPage      `json:"pageInfo"`
}

type linearIssue struct {
	ID          string    `json:"id"`
	Identifier  string    `json:"identifier"`
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    float64   `json:"priority"`
	DueDate     string    `json:"dueDate"`
	CreatedAt   time.Time `json:"createdAt"`
	State       *struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"state"`
	Labels struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
	Assignee *linearPerson `json:"assignee"`
	Parent   *struct {
		Identifier string `json:"identifier"`
	} `json:"parent"`
	Cycle *struct {
		Name     string `json:"name"`
		Number   int    `json:"number"`
		StartsAt string `json:"startsAt"`
		EndsAt   string `json:"endsAt"`
	} `json:"cycle"`
	Project *struct {
		Name string `json:"name"`
	} `json:"project"`
	Comments linearCommentList `json:"comments"`
}

func (l *linear) Fetch(ctx context.Context, found func(int)) (Batch, error) {
	if found == nil {
		found = func(int) {}
	}
	if l.team == "" {
		return Batch{}, errors.New("Give the key of the Linear team, such as ENG.")
	}
	var teams struct {
		Teams struct {
			Nodes []struct {
				ID  string `json:"id"`
				Key string `json:"key"`
			} `json:"nodes"`
		} `json:"teams"`
	}
	if err := l.query(ctx, linearTeamQuery, map[string]any{"key": l.team}, &teams); err != nil {
		return Batch{}, err
	}
	if len(teams.Teams.Nodes) == 0 {
		return Batch{}, fmt.Errorf("Linear has no team with the key %s that this API key can read.", l.team)
	}
	teamID := teams.Teams.Nodes[0].ID
	batch := Batch{Site: "linear:" + teamID, Label: "Linear " + l.team}

	query := linearIssuesQuery
	if l.o.NoComments {
		query = linearIssuesNoCommentsQuery
	}
	read := 0
	var after any
	for {
		var page struct {
			Team *struct {
				Issues struct {
					Nodes    []linearIssue `json:"nodes"`
					PageInfo linearPage    `json:"pageInfo"`
				} `json:"issues"`
			} `json:"team"`
		}
		if err := l.query(ctx, query, map[string]any{"team": teamID, "after": after}, &page); err != nil {
			return Batch{}, err
		}
		if page.Team == nil {
			return Batch{}, fmt.Errorf("Linear has no team with the key %s that this API key can read.", l.team)
		}
		for _, is := range page.Team.Issues.Nodes {
			read++
			item := linearItem(is)
			if l.o.OnlyOpen && !item.Open() {
				continue
			}
			if !l.o.NoComments {
				comments := is.Comments
				all := comments.Nodes
				for comments.PageInfo.HasNextPage && is.ID != "" {
					var more struct {
						Issue *struct {
							Comments linearCommentList `json:"comments"`
						} `json:"issue"`
					}
					vars := map[string]any{"issue": is.ID, "after": comments.PageInfo.EndCursor}
					if err := l.query(ctx, linearCommentsQuery, vars, &more); err != nil {
						return Batch{}, err
					}
					if more.Issue == nil {
						batch.Skipped = append(batch.Skipped, Skip{Key: is.Identifier, Reason: "some comments could not be read"})
						break
					}
					comments = more.Issue.Comments
					all = append(all, comments.Nodes...)
				}
				for _, c := range all {
					item.Comments = append(item.Comments, linearCommentOf(c))
				}
			}
			batch.Items = append(batch.Items, item)
		}
		found(read)
		info := page.Team.Issues.PageInfo
		if !info.HasNextPage || info.EndCursor == "" {
			break
		}
		after = info.EndCursor
	}
	return batch, nil
}

// linearItem turns one Linear issue into an Item, without its comments.
func linearItem(is linearIssue) Item {
	item := Item{
		Key:         is.Identifier,
		URL:         is.URL,
		Title:       is.Title,
		Description: is.Description,
		Priority:    linearPriority(int(is.Priority)),
		DueDate:     linearDay(is.DueDate),
		CreatedAt:   is.CreatedAt,
	}
	if is.State != nil {
		item.Status = Status{Name: is.State.Name, Kind: linearKind(is.State.Type)}
	}
	for _, lb := range is.Labels.Nodes {
		item.Labels = append(item.Labels, lb.Name)
	}
	if is.Assignee != nil {
		item.Assignees = []Person{{Name: is.Assignee.Name, Email: is.Assignee.Email}}
	}
	if is.Parent != nil {
		item.ParentKey = is.Parent.Identifier
	}
	if is.Cycle != nil {
		name := strings.TrimSpace(is.Cycle.Name)
		if name == "" {
			name = "Cycle " + strconv.Itoa(is.Cycle.Number)
		}
		item.Cycle = &Plan{Name: name, StartsOn: linearDay(is.Cycle.StartsAt), EndsOn: linearDay(is.Cycle.EndsAt)}
	}
	if is.Project != nil {
		item.Module = is.Project.Name
	}
	return item
}

func linearCommentOf(c linearComment) Comment {
	out := Comment{ID: c.ID, At: c.CreatedAt, Body: c.Body}
	if c.User != nil {
		out.Author = Person{Name: c.User.Name, Email: c.User.Email}
	}
	return out
}

// linearPriority maps Linear's 0 to 4 onto an kam priority.
func linearPriority(p int) string {
	switch p {
	case 1:
		return "urgent"
	case 2:
		return "high"
	case 3:
		return "medium"
	case 4:
		return "low"
	}
	return "none"
}

// linearKind maps the type of a Linear workflow state onto an kam state group.
func linearKind(t string) string {
	switch t {
	case "backlog", "triage":
		return "backlog"
	case "unstarted":
		return "unstarted"
	case "started":
		return "started"
	case "completed":
		return "completed"
	case "canceled", "cancelled":
		return "cancelled"
	}
	return ""
}

// linearDay keeps the YYYY-MM-DD part of a date or time, or "" when there is none.
func linearDay(s string) string {
	if len(s) >= 10 {
		if _, err := time.Parse("2006-01-02", s[:10]); err == nil {
			return s[:10]
		}
	}
	return ""
}

// query sends one GraphQL request and decodes its data into out.
func (l *linear) query(ctx context.Context, q string, vars map[string]any, out any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"query": q, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, l.api, bytes.NewReader(body))
	if err != nil {
		return errors.New("the Linear address is not valid")
	}
	req.Header.Set("Authorization", l.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := linearClient(l.o).Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New(product.Name + " could not reach Linear. Try again in a moment.")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return errors.New(product.Name + " could not read Linear's answer. Try again in a moment.")
	}
	refused := fmt.Errorf("Linear refused the API key. Check it and that it can read team %s.", l.team)
	wait := errors.New("Linear asks to wait; try again in a few minutes.")
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return refused
	case http.StatusTooManyRequests:
		return wait
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message    string `json:"message"`
			Extensions struct {
				Code string `json:"code"`
				Type string `json:"type"`
			} `json:"extensions"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("Linear answered with status %d that "+product.Name+" could not read.", resp.StatusCode)
	}
	if len(env.Errors) > 0 {
		e := env.Errors[0]
		code := strings.ToUpper(e.Extensions.Code + " " + e.Extensions.Type)
		switch {
		case strings.Contains(code, "RATELIMITED"):
			return wait
		case strings.Contains(code, "AUTHENTICATION"), strings.Contains(code, "FORBIDDEN"),
			strings.Contains(strings.ToLower(e.Message), "authentication"):
			return refused
		}
		msg := e.Message
		if l.key != "" {
			msg = strings.ReplaceAll(msg, l.key, "…")
		}
		return fmt.Errorf("Linear could not answer: %s", msg)
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Linear answered with status %d.", resp.StatusCode)
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return errors.New("Linear's answer was not what " + product.Name + " expected.")
	}
	return nil
}

// linearClient is the HTTP client to call Linear with.
func linearClient(o Options) *http.Client {
	if o.HTTP != nil {
		return o.HTTP
	}
	return &http.Client{Timeout: time.Minute}
}

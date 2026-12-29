package gitlab

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/points/codehost"
	"kam/internal/platform/outside"
	"kam/internal/platform/product"
)

const Kind = "gitlab"

var Family = codehost.Family{
	Kinds: []codehost.Kind{{ID: Kind, Name: "GitLab"}},
	Open: func(_, address, token string) (codehost.Host, error) {
		var headers []outside.Header
		if token != "" {
			var err error
			if headers, err = outside.Headers(outside.Plain, []string{"PRIVATE-TOKEN"}, []string{token}); err != nil {
				return nil, err
			}
		}
		return gitlab{outside.Service{URL: address, Headers: headers}}, nil
	},
	Find: func(ctx context.Context, address, _ string) (string, error) {
		if found, err := (gitlab{outside.Service{URL: address}}).here(ctx); err != nil || !found {
			return "", err
		}
		return Kind, nil
	},
	FilePath: func(rest string) (path, commit, file string, ok bool) {
		match := gitlabFilePath.FindStringSubmatch(rest)
		if match == nil {
			return "", "", "", false
		}
		return match[1], match[2], match[3], true
	},
	// A merge request has its own numbers, which kam keeps below zero.
	Reference: func(kind string, number int64) (word, ref string) {
		if kind == codehost.PullRequest {
			return "MR", fmt.Sprintf("!%d", -number)
		}
		return "issue", fmt.Sprintf("#%d", number)
	},
}

var gitlabFilePath = regexp.MustCompile(`^/((?:[A-Za-z0-9._-]+/)+[A-Za-z0-9._-]+)/-/blob/([0-9a-f]{7,64})/(.+)$`)

type gitlab struct{ service outside.Service }

func (g gitlab) do(ctx context.Context, method, path string, input, output any) (int, error) {
	return codehost.Ask(ctx, g.service, method, "/api/v4"+path, input, output)
}

func (g gitlab) get(ctx context.Context, path string, output any) error {
	_, err := g.do(ctx, http.MethodGet, path, nil, output)
	return err
}

// here reports whether a GitLab is at the address. Without a token, it answers in its own words.
func (g gitlab) here(ctx context.Context) (bool, error) {
	answer, err := codehost.Probe(ctx, g.service, "/api/v4/version")
	return answer.Status == http.StatusUnauthorized && answer.Message == "401 Unauthorized", err
}

func (g gitlab) Account(ctx context.Context) (codehost.Account, error) {
	var user struct {
		ID       int64
		Username string
	}
	err := g.get(ctx, "/user", &user)
	if err == nil && (user.ID <= 0 || user.Username == "") {
		err = codehost.ErrUnknown
	}
	return codehost.Account{ID: user.ID, Login: user.Username}, err
}

type gitlabProject struct {
	ID   int64
	Path string `json:"path_with_namespace"`
}

// Repositories lists where the account is a Reporter or more, who reads the code. Admin is where it is a Maintainer.
// GitLab answers both only as a filter, because the rights in the list leave out those of the groups above.
func (g gitlab) Repositories(ctx context.Context) ([]codehost.Repository, error) {
	all, err := g.projects(ctx, 20)
	if err != nil {
		return nil, err
	}
	maintained, err := g.projects(ctx, 40)
	if err != nil {
		return nil, err
	}
	for i := range all {
		all[i].Admin = slices.ContainsFunc(maintained, func(one codehost.Repository) bool { return one.ID == all[i].ID })
	}
	return all, nil
}

func (g gitlab) projects(ctx context.Context, level int) ([]codehost.Repository, error) {
	all, seen := []codehost.Repository{}, map[int64]bool{}
	for page := 1; page <= 20; page++ {
		var found []gitlabProject
		if err := g.get(ctx, fmt.Sprintf("/projects?membership=true&min_access_level=%d&simple=true&order_by=last_activity_at&per_page=100&page=%d", level, page), &found); err != nil {
			return nil, err
		}
		for _, one := range found {
			if one.ID > 0 && one.Path != "" && !seen[one.ID] {
				seen[one.ID] = true
				all = append(all, codehost.Repository{ID: one.ID, Path: one.Path, Admin: true})
			}
		}
		if len(found) < 100 {
			break
		}
	}
	return all, nil
}

func (g gitlab) project(ctx context.Context, which string) (codehost.Repository, error) {
	var found struct {
		gitlabProject
		Permissions struct {
			Project *struct {
				Level int `json:"access_level"`
			} `json:"project_access"`
			Group *struct {
				Level int `json:"access_level"`
			} `json:"group_access"`
		}
	}
	if err := g.get(ctx, "/projects/"+url.PathEscape(which), &found); err != nil {
		return codehost.Repository{}, err
	}
	if found.ID <= 0 || found.Path == "" {
		return codehost.Repository{}, errors.New("the host answered without a project")
	}
	rights := found.Permissions
	return codehost.Repository{ID: found.ID, Path: found.Path, Admin: rights.Project != nil && rights.Project.Level >= 40 || rights.Group != nil && rights.Group.Level >= 40}, nil
}

func (g gitlab) Repository(ctx context.Context, id int64) (codehost.Repository, error) {
	found, err := g.project(ctx, strconv.FormatInt(id, 10))
	if err == nil && found.ID != id {
		return codehost.Repository{}, errors.New("the host answered with another repository")
	}
	return found, err
}

// gitlabTime reads the time of the API, and the one that webhooks had before GitLab 19.
type gitlabTime struct{ time.Time }

func (t *gitlabTime) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil || text == "" {
		return err
	}
	var err error
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05 UTC", "2006-01-02 15:04:05 -0700"} {
		if t.Time, err = time.Parse(layout, text); err == nil {
			return nil
		}
	}
	return err
}

type gitlabSubject struct {
	Number       int64 `json:"iid"`
	ProjectID    int64 `json:"project_id"`
	Title        string
	Description  string
	State        string
	Draft        bool
	Unfinished   bool       `json:"work_in_progress"` // What older versions say for a draft.
	Branch       string     `json:"source_branch"`
	UpdatedAt    gitlabTime `json:"updated_at"`
	Confidential bool
}

func (s gitlabSubject) shape(kind string) codehost.Subject {
	state := "open" // A merge request is locked while GitLab merges it.
	switch {
	case s.State == "merged" || s.State == "closed":
		state = s.State
	case s.Draft || s.Unfinished:
		state = "draft"
	}
	return codehost.Subject{Kind: kind, Number: codehost.Signed(kind, s.Number), Title: s.Title, Body: s.Description, State: state, Branch: s.Branch, UpdatedAt: s.UpdatedAt.Time, Confidential: s.Confidential}
}

func gitlabPart(kind string) string {
	if kind == codehost.PullRequest {
		return "merge_requests"
	}
	return "issues"
}

func (g gitlab) Subject(ctx context.Context, path, kind string, number int64) (codehost.Repository, codehost.Subject, error) {
	source, err := g.project(ctx, path)
	if err != nil {
		return codehost.Repository{}, codehost.Subject{}, err
	}
	var found gitlabSubject
	if err := g.get(ctx, fmt.Sprintf("/projects/%d/%s/%d", source.ID, gitlabPart(kind), codehost.Signed(kind, number)), &found); err != nil {
		return codehost.Repository{}, codehost.Subject{}, err
	}
	if found.ProjectID != source.ID || found.Number != codehost.Signed(kind, number) || found.UpdatedAt.IsZero() {
		return codehost.Repository{}, codehost.Subject{}, errors.New("the host answered with another subject")
	}
	return source, found.shape(kind), nil
}

// Readable matters because confidential issues, guests and features for members only all hide things in a project that
// the account can open. The lists of GitLab leave out what the account may not read.
func (g gitlab) Readable(ctx context.Context, from codehost.Repository, kind string, numbers []int64) ([]codehost.Subject, error) {
	all := []codehost.Subject{}
	for some := range slices.Chunk(numbers, 50) {
		query := url.Values{"per_page": {"100"}, "scope": {"all"}}
		for _, one := range some {
			query.Add("iids[]", strconv.FormatInt(codehost.Signed(kind, one), 10))
		}
		var found []gitlabSubject
		if err := g.get(ctx, fmt.Sprintf("/projects/%d/%s?%s", from.ID, gitlabPart(kind), query.Encode()), &found); err != nil {
			if errors.Is(err, codehost.ErrHidden) {
				err = nil
			}
			return all, err
		}
		for _, one := range found {
			if one.ProjectID == from.ID {
				all = append(all, one.shape(kind))
			}
		}
	}
	return all, nil
}

func (g gitlab) ReadsCode(ctx context.Context, from codehost.Repository) (bool, error) {
	err := g.get(ctx, fmt.Sprintf("/projects/%d/repository/branches?per_page=1", from.ID), nil)
	if errors.Is(err, codehost.ErrHidden) {
		return false, nil
	}
	return err == nil, err
}

// gitlabKey is the key of the signatures, which has to be 32 bytes long.
func gitlabKey(secret string) []byte {
	key := sha256.Sum256([]byte(secret))
	return key[:]
}

func (g gitlab) Watch(ctx context.Context, path, address, secret string) (int64, error) {
	hook := map[string]any{"url": address, "issues_events": true, "merge_requests_events": true, "push_events": true,
		// What not everyone in the project may read is not sent to kam.
		"confidential_issues_events": false, "enable_ssl_verification": true}
	// Since 19.1 GitLab signs its messages. Older versions only send the secret along.
	var now struct{ Version string }
	var major, minor int
	if err := g.get(ctx, "/version", &now); err != nil {
		return 0, err
	}
	_, _ = fmt.Sscanf(now.Version, "%d.%d", &major, &minor)
	if major > 19 || major == 19 && minor >= 1 {
		hook["signing_token"] = "whsec_" + base64.StdEncoding.EncodeToString(gitlabKey(secret))
	} else {
		hook["token"] = secret
	}
	var made struct{ ID int64 }
	status, err := g.do(ctx, http.MethodPost, "/projects/"+url.PathEscape(path)+"/hooks", hook, &made)
	if status == http.StatusUnprocessableEntity {
		err = fmt.Errorf("%w: %w", codehost.ErrAddress, outside.Problem("GitLab did not accept the address of "+product.Name+
			". If "+product.Name+" is in your own network, an administrator of GitLab has to allow webhooks to the local network, "+
			"under Admin, Settings, Network, Outbound requests."))
	}
	return made.ID, err
}

func (g gitlab) Unwatch(ctx context.Context, path string, hook int64) error {
	_, err := g.do(ctx, http.MethodDelete, fmt.Sprintf("/projects/%s/hooks/%d", url.PathEscape(path), hook), nil, nil)
	return err
}

// gitlabSent checks a signature, or else the secret that older versions send.
func gitlabSent(header http.Header, body []byte, secret string, now time.Time) bool {
	if secret == "" {
		return false
	}
	signatures := header.Get("webhook-signature")
	if signatures == "" {
		return hmac.Equal([]byte(header.Get("X-Gitlab-Token")), []byte(secret))
	}
	seconds, err := strconv.ParseInt(header.Get("webhook-timestamp"), 10, 64)
	if err != nil || now.Sub(time.Unix(seconds, 0)).Abs() > 5*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, gitlabKey(secret))
	mac.Write([]byte(header.Get("webhook-id") + "." + header.Get("webhook-timestamp") + "."))
	mac.Write(body)
	want := []byte("v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	for one := range strings.FieldsSeq(signatures) {
		if hmac.Equal([]byte(one), want) {
			return true
		}
	}
	return false
}

func (g gitlab) Event(header http.Header, body []byte, secret string) (codehost.Event, error) {
	if !gitlabSent(header, body, secret, time.Now()) {
		return codehost.Event{}, codehost.ErrSignature
	}
	var sent struct {
		Kind    string          `json:"object_kind"`
		Project gitlabProject   `json:"project"`
		Subject json.RawMessage `json:"object_attributes"`
		Ref     string
		After   string
		Commits []struct{ ID, Message string }
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		return codehost.Event{}, err
	}
	// GitLab sends the same Idempotency-Key when it tries a message again. Older versions send none.
	event := codehost.Event{Name: sent.Kind, Delivery: codehost.Delivery(header.Get("Idempotency-Key")), Repository: codehost.Repository{ID: sent.Project.ID, Path: sent.Project.Path}}
	switch sent.Kind {
	case "issue", "merge_request":
		var from gitlabSubject
		if err := json.Unmarshal(sent.Subject, &from); err != nil {
			return codehost.Event{}, err
		}
		if from.Number <= 0 || from.Confidential {
			break // Someone can still turn on confidential events at the webhook.
		}
		kind := codehost.Issue
		if sent.Kind == "merge_request" {
			kind = codehost.PullRequest
		}
		one := from.shape(kind)
		event.Subject = &one
	case "push":
		branch, ok := strings.CutPrefix(sent.Ref, "refs/heads/")
		if !ok {
			break
		}
		event.Branch, event.Gone = branch, strings.Trim(sent.After, "0") == ""
		for _, one := range sent.Commits {
			event.Changes = append(event.Changes, codehost.Change{Hash: one.ID, Message: one.Message})
		}
	}
	return event, nil
}

// New versions open issues under work_items too.
var (
	gitlabSubjectPath = regexp.MustCompile(`^/((?:[A-Za-z0-9._-]+/)+[A-Za-z0-9._-]+)/-/(merge_requests|issues|work_items)/([1-9][0-9]{0,8})(?:/.*)?$`)
	gitlabRefPath     = regexp.MustCompile(`^/((?:[A-Za-z0-9._-]+/)+[A-Za-z0-9._-]+)/-/(commit/([0-9a-fA-F]{7,64})/?|tree/(.{1,1000}?)/?)$`)
)

func (g gitlab) ParseURL(typed string) (path, kind string, number int64, ref string, ok bool) {
	rest, inside := codehost.Below(g.service.URL, typed)
	if !inside {
		return "", "", 0, "", false
	}
	if match := gitlabRefPath.FindStringSubmatch(rest); match != nil {
		kind, ref = codehost.Branch, match[4]
		if match[3] != "" {
			kind, ref = codehost.Commit, strings.ToLower(match[3])
		}
		if !plainParts(match[1]) || !plainParts(ref) {
			return "", "", 0, "", false
		}
		return match[1], kind, 0, ref, true
	}
	match := gitlabSubjectPath.FindStringSubmatch(rest)
	if match == nil || !plainParts(match[1]) {
		return "", "", 0, "", false
	}
	number, err := strconv.ParseInt(match[3], 10, 64)
	kind = codehost.Issue
	if match[2] == "merge_requests" {
		kind = codehost.PullRequest
	}
	return match[1], kind, codehost.Signed(kind, number), "", err == nil
}

// plainParts reports whether no part of a path is empty or only dots.
func plainParts(path string) bool {
	for one := range strings.SplitSeq(path, "/") {
		if strings.Trim(one, ".") == "" {
			return false
		}
	}
	return true
}

func (g gitlab) FindRef(ctx context.Context, path, kind, ref string) (codehost.Repository, codehost.Ref, error) {
	source, err := g.project(ctx, path)
	if err != nil {
		return codehost.Repository{}, codehost.Ref{}, err
	}
	at := fmt.Sprintf("/projects/%d/repository", source.ID)
	if kind == codehost.Commit {
		var found struct{ ID, Message string }
		err := g.get(ctx, at+"/commits/"+url.PathEscape(ref), &found)
		return source, codehost.Ref{Kind: kind, Name: found.ID, Message: found.Message}, err
	}
	found, err := codehost.FindBranch(ref, func(name string) (codehost.Ref, error) {
		var branch struct{ Name string }
		err := g.get(ctx, at+"/branches/"+url.PathEscape(name), &branch)
		return codehost.Ref{Kind: kind, Name: branch.Name}, err
	})
	return source, found, err
}

func (g gitlab) SubjectURL(path, kind string, number int64) string {
	return fmt.Sprintf("%s/%s/-/%s/%d", g.service.URL, codehost.Escaped(path), gitlabPart(kind), codehost.Signed(kind, number))
}

func (g gitlab) RefURL(path, kind, ref string) string {
	part := "tree"
	if kind == codehost.Commit {
		part = "commit"
	}
	return g.service.URL + "/" + codehost.Escaped(path) + "/-/" + part + "/" + codehost.Escaped(ref)
}

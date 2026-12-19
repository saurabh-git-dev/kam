package imports

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"kam/internal/platform/outside"
)

// Request is what the admin typed to start an import. The secrets in it go to the source and nowhere else.
type Request struct {
	// Source is where to import from; a CSV file comes as a form, not here.
	Source     string `json:"source" check:"required" enum:"linear,jira,github"`
	Token      string `json:"token" check:"max=4000"`
	Email      string `json:"email" check:"max=4000"`
	Site       string `json:"site" check:"max=4000"`
	Team       string `json:"team" check:"max=4000"`
	Project    string `json:"project" check:"max=4000"`
	Repository string `json:"repository" check:"max=4000"`
	API        string `json:"api" check:"max=4000"`
	OnlyOpen   bool   `json:"onlyOpen"`
	NoComments bool   `json:"noComments"`
	// FileName and File are the CSV file.
	FileName string `json:"-"`
	File     []byte `json:"-"`
}

// Inputs is what the admin typed apart from secrets. The next import starts with it filled in.
type Inputs struct {
	Site       string `json:"site,omitempty"`
	Team       string `json:"team,omitempty"`
	Project    string `json:"project,omitempty"`
	Repository string `json:"repository,omitempty"`
	API        string `json:"api,omitempty"`
}

// Remembered keeps what may be shown again: never the token, the email or the file.
func (r Request) Remembered() Inputs {
	trim := strings.TrimSpace
	return Inputs{Site: trim(r.Site), Team: trim(r.Team), Project: trim(r.Project), Repository: trim(r.Repository), API: trim(r.API)}
}

// most is how long one answer of a tracker may be.
const most = 64 << 20

// client keeps the rules for addresses an admin typed, sends to that address only and follows no redirect.
func client(address string) *http.Client {
	return outside.Service{URL: address}.Large(context.Background(), most)
}

// Open makes the source the request names, or says what is missing.
func Open(r Request) (Source, error) {
	o := Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments}
	need := func(values ...string) bool {
		for _, v := range values {
			if strings.TrimSpace(v) == "" {
				return false
			}
		}
		return true
	}
	switch r.Source {
	case "linear":
		if !need(r.Token, r.Team) {
			return nil, Problem("Enter a Linear API key and the key of the team, such as ENG.")
		}
		o.HTTP = client("https://api.linear.app/graphql")
		return NewLinear(strings.TrimSpace(r.Token), strings.TrimSpace(r.Team), o), nil
	case "jira":
		if !need(r.Token, r.Email, r.Site, r.Project) {
			return nil, Problem("Enter the Jira site, your email, an API token and the project key.")
		}
		site := strings.TrimSpace(r.Site)
		if !strings.Contains(site, "://") {
			site = "https://" + site
		}
		u, err := url.Parse(site)
		if err != nil || u.Hostname() == "" {
			return nil, Problem("Enter the Jira site as it is in your browser, such as example.atlassian.net.")
		}
		o.HTTP = client("https://" + strings.ToLower(u.Host))
		return NewJira(u.Host, strings.TrimSpace(r.Email), strings.TrimSpace(r.Token), strings.TrimSpace(r.Project), o), nil
	case "github":
		// The token may be left out for a public repository.
		if !need(r.Repository) {
			return nil, Problem("Enter the repository as owner/name.")
		}
		api := "https://api.github.com"
		if strings.TrimSpace(r.API) != "" {
			base, err := outside.BaseAddress(r.API)
			if err != nil {
				return nil, Problem("Enter the GitHub API address in full, such as https://github.example.com/api/v3.")
			}
			api = base
		}
		o.HTTP = client(api)
		return NewGitHub(api, strings.TrimSpace(r.Token), strings.TrimSpace(r.Repository), o), nil
	case "csv":
		if len(r.File) == 0 {
			return nil, Problem("Choose a CSV file.")
		}
		return NewCSV(r.FileName, r.File, o), nil
	}
	return nil, Problem("Choose where to import from: Linear, Jira, GitHub or a CSV file.")
}

package imports

import (
	"net/url"
	"strings"

	"kam/internal/contracts/importer"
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
	FileName   string `json:"-"`
	File       []byte `json:"-"`
}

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

func Open(r Request) (importer.Source, error) {
	o := importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments}
	switch r.Source {
	case "linear":
		if !importer.Filled(r.Token, r.Team) {
			return nil, importer.Problem("Enter a Linear API key and the key of the team, such as ENG.")
		}
		o.HTTP = importer.Client("https://api.linear.app/graphql")
		return NewLinear(strings.TrimSpace(r.Token), strings.TrimSpace(r.Team), o), nil
	case "jira":
		if !importer.Filled(r.Token, r.Email, r.Site, r.Project) {
			return nil, importer.Problem("Enter the Jira site, your email, an API token and the project key.")
		}
		site := strings.TrimSpace(r.Site)
		if !strings.Contains(site, "://") {
			site = "https://" + site
		}
		u, err := url.Parse(site)
		if err != nil || u.Hostname() == "" {
			return nil, importer.Problem("Enter the Jira site as it is in your browser, such as example.atlassian.net.")
		}
		o.HTTP = importer.Client("https://" + strings.ToLower(u.Host))
		return NewJira(u.Host, strings.TrimSpace(r.Email), strings.TrimSpace(r.Token), strings.TrimSpace(r.Project), o), nil
	case "github":
		// The token may be left out for a public repository.
		if !importer.Filled(r.Repository) {
			return nil, importer.Problem("Enter the repository as owner/name.")
		}
		api := "https://api.github.com"
		if strings.TrimSpace(r.API) != "" {
			base, err := outside.BaseAddress(r.API)
			if err != nil {
				return nil, importer.Problem("Enter the GitHub API address in full, such as https://github.example.com/api/v3.")
			}
			api = base
		}
		o.HTTP = importer.Client(api)
		return NewGitHub(api, strings.TrimSpace(r.Token), strings.TrimSpace(r.Repository), o), nil
	case "csv":
		if len(r.File) == 0 {
			return nil, importer.Problem("Choose a CSV file.")
		}
		return NewCSV(r.FileName, r.File, o), nil
	}
	return nil, importer.Problem("Choose where to import from: Linear, Jira, GitHub or a CSV file.")
}

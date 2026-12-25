package pilot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
)

type Sources struct {
	Service      Service
	Person       app.Person
	repositories map[repositoryKey]lookedUp
	code         knownCode
}

// lookedUp is a repository as the person sees it. An empty path means that they cannot open it.
type lookedUp struct {
	path string
	open bool
}

func (p *Sources) File(ctx context.Context, id uuid.UUID, limit int64) ([]byte, error) {
	if p.Service.Attachments == nil {
		return nil, errors.New("no file storage")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	res, err := p.Service.Attachments.Get(ctx, id.String())
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("file storage answered %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

type linkedRow struct {
	host               uuid.UUID
	repository, number int64
	kind, title, state string
}

func (p *Sources) Code(ctx context.Context, who assistant.Caller, project string, item uuid.UUID) (assistant.CodeLinks, error) {
	var found assistant.CodeLinks
	linked, err := codehosts.ItemCodeLinks(ctx, p.Service.DB, codehosts.ItemCodeLinksParams{Key: project, ItemID: item, Actor: who.Person})
	if err != nil || len(linked) == 0 {
		return found, err
	}
	// A host reached through an app only counts while its app is installed, as in the web app.
	places, err := p.Service.CodeHosts.Places(ctx)
	if err != nil {
		return found, err
	}
	names := map[uuid.UUID]string{}
	var rows []linkedRow
	for _, place := range places {
		names[place.ID()] = place.Name()
		for _, row := range linked {
			if row.HostID == place.ID() {
				rows = append(rows, linkedRow{row.HostID, row.RepositoryID, row.Number, row.Kind, row.Title, row.State})
			}
		}
	}
	if len(rows) == 0 {
		return found, nil
	}
	if p.repositories == nil {
		p.repositories = map[repositoryKey]lookedUp{}
	}
	var hosts []uuid.UUID
	for _, row := range rows {
		if !slices.Contains(hosts, row.host) {
			hosts = append(hosts, row.host)
		}
	}
	for _, host := range hosts {
		links, err := p.linkedOn(ctx, host, names[host], rows)
		switch {
		case errors.Is(err, assistant.ErrNoAccount):
			found.Unlinked = append(found.Unlinked, names[host])
		case err != nil:
			log.Printf("Pilot could not look up linked work on %s: %v", names[host], err)
			found.Unreached = append(found.Unreached, names[host])
		default:
			found.Links = append(found.Links, links...)
		}
	}
	return found, nil
}

// linkedOn gives what is linked on one host and what the person can read there. What they cannot open is not even
// mentioned, as in the web app.
func (p *Sources) linkedOn(ctx context.Context, host uuid.UUID, name string, rows []linkedRow) ([]assistant.CodeLink, error) {
	reader, err := p.reader(ctx, host)
	if err != nil {
		return nil, err
	}
	if reader == nil {
		return nil, assistant.ErrNoAccount
	}
	ctx, cancel := codehosts.CodeHostContext(ctx)
	defer cancel()
	type group struct {
		repository int64
		kind       string
	}
	numbers := map[group][]int64{}
	for _, row := range rows {
		if row.host != host {
			continue
		}
		key := repositoryKey{host, row.repository}
		known, ok := p.repositories[key]
		if !ok {
			path, open, err := reader.Look(ctx, row.repository)
			if err != nil && !errors.Is(err, codehost.ErrHidden) {
				return nil, err
			}
			known = lookedUp{path, open}
			p.repositories[key] = known
		}
		if known.path != "" {
			numbers[group{row.repository, row.kind}] = append(numbers[group{row.repository, row.kind}], row.number)
		}
	}
	// Some hosts hide single issues in a repository that the person can open, such as confidential ones on GitLab.
	readable := map[group][]int64{}
	for which, all := range numbers {
		readable[which] = all
		if checks, ok := reader.(codehost.Host); ok {
			subjects, err := checks.Readable(ctx, codehost.Repository{ID: which.repository, Path: p.repositories[repositoryKey{host, which.repository}].path}, which.kind, all)
			if err != nil {
				return nil, err
			}
			readable[which] = nil
			for _, one := range subjects {
				readable[which] = append(readable[which], one.Number)
			}
		}
	}
	var links []assistant.CodeLink
	for _, row := range rows {
		if row.host != host || !slices.Contains(readable[group{row.repository, row.kind}], row.number) {
			continue
		}
		known := p.repositories[repositoryKey{host, row.repository}]
		links = append(links, assistant.CodeLink{Host: host, HostName: name, Path: known.path, Repository: row.repository, Number: row.number, Kind: row.kind,
			Title: row.title, State: row.state, URL: reader.SubjectURL(known.path, row.kind, row.number), Open: known.open})
	}
	return links, nil
}

func (p *Sources) ReadCode(ctx context.Context, who assistant.Caller, link assistant.CodeLink) (assistant.CodeWork, error) {
	reader, err := p.reader(ctx, link.Host)
	if err != nil {
		return assistant.CodeWork{}, err
	}
	if reader == nil {
		return assistant.CodeWork{}, assistant.ErrNoAccount
	}
	ctx, cancel := codehosts.CodeHostContext(ctx)
	defer cancel()
	return reader.Discussion(ctx, codehost.Repository{ID: link.Repository, Path: link.Path}, link.Kind, link.Number)
}

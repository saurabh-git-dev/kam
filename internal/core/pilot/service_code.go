package pilot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"kam/internal/contracts/codehost"
	"kam/internal/core/codehosts"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	codeTime = 2 * time.Minute
	// Each of them stays in memory until the answer is finished.
	maxCodebases = 5
	maxChecked   = 30
)

// loading keeps several large repositories from being unpacked at the same moment.
var loading = make(chan struct{}, 2)

type repositoryKey struct {
	host uuid.UUID // Zero for GitHub.
	id   int64
}

// knownCode remembers the code for one answer, so that everything in it is from the same commit.
type knownCode struct {
	listed  bool
	missing bool
	all     []assistant.Repository
	keys    map[string]repositoryKey
	readers map[uuid.UUID]codehost.Code
	bases   map[repositoryKey]*assistant.Codebase
	// others are the rest of what the workspace's hosts reach for this person, listed once (ATL-230).
	othersListed bool
	others       []assistant.Repository
	unlinked     []string
}

// reader signs in to a host as the person who asks. It is nil when they have no account there.
func (p *Sources) reader(ctx context.Context, host uuid.UUID) (codehost.Code, error) {
	if found, ok := p.code.readers[host]; ok {
		return found, nil
	}
	if p.code.readers == nil {
		p.code.readers = map[uuid.UUID]codehost.Code{}
	}
	place, err := p.Service.CodeHosts.Place(ctx, host.String())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, codehosts.ErrNotInstalled) {
		return nil, err
	}
	var reader codehost.Code
	if err == nil {
		if reader, err = place.Reader(ctx, p.Person); err != nil {
			return nil, err
		}
	}
	p.code.readers[host] = reader
	return reader, nil
}

func (p *Sources) Repositories(ctx context.Context, who assistant.Caller) ([]assistant.Repository, bool, error) {
	if p.code.listed {
		return p.code.all, p.code.missing, nil
	}
	p.code = knownCode{keys: map[string]repositoryKey{}, readers: map[uuid.UUID]codehost.Code{}, bases: map[repositoryKey]*assistant.Codebase{}}
	rows, err := p.Service.Queries.ProjectRepositories(ctx, queries.ProjectRepositoriesParams{Keys: who.Source, Actor: p.Person.ID})
	if err != nil {
		return nil, false, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	seen := map[repositoryKey]int{}
	for _, row := range rows {
		key := repositoryKey{host: row.HostID, id: row.RepositoryID}
		if at, ok := seen[key]; ok {
			if at >= 0 {
				p.code.all[at].Projects = append(p.code.all[at].Projects, row.Key)
			}
			continue
		}
		if len(seen) == maxChecked {
			break
		}
		seen[key] = -1
		reader, err := p.reader(ctx, key.host)
		if err != nil {
			return nil, false, err
		}
		if reader == nil {
			p.code.missing = true
			continue
		}
		source, err := reader.Source(ctx, key.id)
		if source.Path == "" {
			// What this person cannot open is not mentioned.
			if errors.Is(err, codehost.ErrSignIn) {
				p.code.missing = true
			} else if err != nil && !errors.Is(err, codehost.ErrHidden) {
				log.Printf("A repository could not be checked: %v", err)
			}
			continue
		}
		one := assistant.Repository{Source: source, Name: source.Path, Projects: []string{row.Key}}
		switch {
		case errors.Is(err, codehost.ErrEmpty):
			one.Broken = "It has no code yet."
		case errors.Is(err, codehost.ErrHidden):
			one.Broken = "Its code may not be read. The linked account, or the app that " + product.Name + " uses there, needs permission to read code."
		case err != nil:
			log.Printf("The code of a repository could not be checked: %v", err)
			one.Broken = "The code host did not answer."
		}
		// Two hosts can have a repository with the same name.
		for n := 2; ; n++ {
			if _, taken := p.code.keys[strings.ToLower(one.Name)]; !taken {
				break
			}
			one.Name = fmt.Sprintf("%s (%d)", source.Path, n)
		}
		p.code.keys[strings.ToLower(one.Name)] = key
		seen[key] = len(p.code.all)
		p.code.all = append(p.code.all, one)
	}
	p.code.listed = true
	return p.code.all, p.code.missing, nil
}

// OtherRepositories lists by name what the workspace's hosts reach and the person's own accounts can open, besides the
// repositories of the chat's projects and those of projects where Pilot may not read code. Each is checked only when it
// is read.
func (p *Sources) OtherRepositories(ctx context.Context, who assistant.Caller) ([]assistant.Repository, []string, error) {
	if _, _, err := p.Repositories(ctx, who); err != nil {
		return nil, nil, err
	}
	if p.code.othersListed {
		return p.code.others, p.code.unlinked, nil
	}
	found, unlinked, err := p.Service.CodeHosts.ReachableRepositories(ctx, p.Person)
	if err != nil {
		return nil, nil, err
	}
	// Those already listed, and those of projects that keep Pilot out of their code.
	known := map[repositoryKey]bool{}
	for _, key := range p.code.keys {
		known[key] = true
	}
	closed, err := p.Service.Queries.ClosedRepositories(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, one := range closed {
		key := repositoryKey{host: one.HostID, id: one.RepositoryID}
		known[key] = true
	}
	for _, one := range found {
		key := repositoryKey{host: one.Host, id: one.ID}
		if known[key] {
			continue
		}
		known[key] = true
		other := assistant.Repository{ID: one.ID, Path: one.Name, Name: one.Name, Other: true}
		for n := 2; ; n++ {
			if _, taken := p.code.keys[strings.ToLower(other.Name)]; !taken {
				break
			}
			other.Name = fmt.Sprintf("%s (%d)", one.Name, n)
		}
		p.code.keys[strings.ToLower(other.Name)] = key
		p.code.others = append(p.code.others, other)
	}
	p.code.othersListed, p.code.unlinked = true, unlinked
	return p.code.others, p.code.unlinked, nil
}

func (p *Sources) Codebase(ctx context.Context, who assistant.Caller, from assistant.Repository) (*assistant.Codebase, error) {
	key, ok := p.code.keys[strings.ToLower(from.Name)]
	if !ok {
		return nil, assistant.ErrNotFound
	}
	if found := p.code.bases[key]; found != nil {
		return found, nil
	}
	if len(p.code.bases) >= maxCodebases {
		return nil, codehost.ErrTooMany
	}
	ctx, cancel := context.WithTimeout(ctx, codeTime)
	defer cancel()
	if from.Other {
		// Listed by name only: now it is opened as the person, who may still not read its code.
		reader, err := p.reader(ctx, key.host)
		if err != nil {
			return nil, err
		}
		if reader == nil {
			return nil, assistant.ErrNoAccount
		}
		source, err := reader.Source(ctx, key.id)
		if source.Path == "" {
			if errors.Is(err, codehost.ErrSignIn) {
				return nil, err
			}
			return nil, assistant.ErrCannotRead
		}
		if err != nil {
			return nil, err
		}
		from.Source = source
	}
	select {
	case loading <- struct{}{}:
		defer func() { <-loading }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	reader := p.code.readers[key.host]
	packed, err := reader.Archive(ctx, from.Source)
	if err != nil {
		return nil, err
	}
	defer packed.Close()
	files, more, err := codehost.ReadTree(packed, assistant.NotKept)
	if err != nil {
		return nil, err
	}
	base := &assistant.Codebase{Repository: from, Files: files, More: more, URL: func(file string, line int) string { return reader.FileURL(from.Source, file, line) }}
	p.code.bases[key] = base
	return base, nil
}

func (p *Sources) SourceHistory(ctx context.Context, who assistant.Caller, from assistant.Repository, file string) ([]codehost.Past, error) {
	key, ok := p.code.keys[strings.ToLower(from.Name)]
	if !ok {
		return nil, assistant.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	return p.code.readers[key.host].History(ctx, from.Source, file)
}

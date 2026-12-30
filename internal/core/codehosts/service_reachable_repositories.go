package codehosts

import (
	"context"
	"errors"
	"log"

	"kam/internal/core/app"

	"github.com/google/uuid"
)

// ReachableRepository is a repository at one of the workspace's hosts, with the ID of its host.
type ReachableRepository struct {
	Host uuid.UUID
	ID   int64
	Name string
}

// ReachableRepositories lists every repository that the workspace's hosts reach and that the person's own accounts can
// open: on GitHub, those of the App's active installation, read with their user token; on another connected
// host, what their linked account owns or works on. Nothing outside the workspace's hosts is listed. Unlinked names the
// hosts where the person has no account that works, so what is there is missing.
func (s Service) ReachableRepositories(ctx context.Context, person app.Person) (found []ReachableRepository, unlinked []string, err error) {
	remotes, err := s.Remotes(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, remote := range remotes {
		seen, err := remote.Repositories(ctx, person, false)
		if errors.Is(err, ErrNoAccount) {
			unlinked = append(unlinked, remote.Name())
			continue
		}
		if err != nil {
			log.Printf("The repositories of a person at %s could not be listed: %v", remote.Name(), err)
			continue
		}
		for _, one := range seen {
			found = append(found, ReachableRepository{Host: remote.ID(), ID: one.ID, Name: one.Name})
		}
	}
	return found, unlinked, nil
}

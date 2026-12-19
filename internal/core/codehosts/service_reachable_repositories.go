package codehosts

import (
	"context"
	"errors"
	"log"

	"kam/internal/core/app"

	"github.com/google/uuid"
)

// ReachableRepository is a repository at one of the workspace's hosts. Host is uuid.Nil for GitHub.
type ReachableRepository struct {
	Host uuid.UUID
	ID   int64
	Name string
}

// ReachableRepositories lists every repository that the workspace's hosts reach and that the person's own accounts can
// open (ATL-230): on GitHub, those of the App's active installation, read with their user token; on another connected
// host, what their linked account owns or works on. Nothing outside the workspace's hosts is listed. Unlinked names the
// hosts where the person has no account that works, so what is there is missing.
func (s Service) ReachableRepositories(ctx context.Context, person app.Person) (found []ReachableRepository, unlinked []string, err error) {
	places, err := s.Places(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, place := range places {
		seen, err := place.Repositories(ctx, person, false)
		if errors.Is(err, ErrNoAccount) {
			unlinked = append(unlinked, place.Name())
			continue
		}
		if err != nil {
			log.Printf("The repositories of a person at %s could not be listed: %v", place.Name(), err)
			continue
		}
		for _, one := range seen {
			found = append(found, ReachableRepository{Host: place.ID(), ID: one.ID, Name: one.Name})
		}
	}
	return found, unlinked, nil
}

package app

import (
	"context"
	"log"
)

// pilotRound finds the answers of Pilot that stopped with their app. One that stopped a short while ago runs again,
// once, for the person who asked; others hold their messages and say so where they were asked.
func (s Jobs) pilotRound(ctx context.Context) {
	err := s.Pilot.Interrupted(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("Stopped answers of Pilot could not be looked at: %v", err)
	}
	s.saveRun(ctx, workPilot, failed("Looking at stopped answers of Pilot", err))
}

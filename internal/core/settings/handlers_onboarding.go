package settings

import (
	"context"
	"kam/internal/core/app"
	"slices"

	"kam/internal/core/base"
	"kam/internal/core/codehosts"
	"kam/internal/core/pilot"
	"kam/internal/core/projects"

	"github.com/gin-gonic/gin"
)

// The steps after the first account, in their order. After the last one, a card lists what is left until it is done.
var onboardingSteps = []string{"team", "email", "project", "people", onboardingCard, onboardingDone}

const (
	onboardingCard = "card"
	onboardingDone = "done"
)

func (s Handlers) ShowOnboarding(c *gin.Context) {
	ctx := c.Request.Context()
	now, err := s.Queries.Onboarding(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	answer := ShowOnboardingAnswer{Step: now.Step, Left: []string{}}
	if now.Step == onboardingDone {
		c.JSON(200, answer)
		return
	}
	if answer.Left, err = s.leftToSetUp(ctx, now.Named, now.People > 1); err != nil {
		base.SettingsError(c, err)
		return
	}
	// It ends for good, so something that is taken away later does not bring the card back.
	if now.Step == onboardingCard && len(answer.Left) == 0 {
		if _, err := s.Queries.SetOnboarding(ctx, onboardingDone); err != nil {
			base.SettingsError(c, err)
			return
		}
		answer.Step = onboardingDone
	}
	c.JSON(200, answer)
}

func (s Handlers) leftToSetUp(ctx context.Context, named, people bool) ([]string, error) {
	project, err := projects.AnyProject(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	chat, err := s.ExternalConversation.Connected(ctx)
	if err != nil {
		return nil, err
	}
	codeHost, err := codehosts.AnyCodeHost(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	ai, err := pilot.Settings(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	left := []string{}
	for _, one := range []struct {
		what string
		done bool
	}{
		{"team", named}, {"email", s.EmailOn(ctx, app.Transactional)}, {"project", project}, {"people", people},
		{"chat", chat}, {"codehost", codeHost}, {"pilot", ai.Enabled && ai.HasProvider},
	} {
		if !one.done {
			left = append(left, one.what)
		}
	}
	return left, nil
}

// SetOnboarding goes on to a step, or ends it all with done.
func (s Handlers) SetOnboarding(c *gin.Context) {
	var input SetOnboardingInput
	if !base.Bind(c, &input) {
		return
	}
	if !slices.Contains(onboardingSteps, input.Step) {
		base.Refuse(c, base.FieldError{Pointer: "#/step", Detail: "Choose team, email, project, people, card or done."})
		return
	}
	changed, err := s.Queries.SetOnboarding(c.Request.Context(), input.Step)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if changed == 0 && input.Step != onboardingDone {
		base.Problem(c, base.Conflict, "Setting up is over already.")
		return
	}
	c.Status(204)
}

type ShowOnboardingAnswer struct {
	Left []string `json:"left" doc:"What is not set up yet: team, email, project, people, chat, codehost or pilot. Empty once the step is done."`
	Step string   `json:"step" doc:"team, email, project, people, card or done."`
}

type SetOnboardingInput struct {
	Step string `json:"step,omitempty" check:"required,max=20"`
}

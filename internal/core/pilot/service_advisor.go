package pilot

import (
	"context"
	"errors"
	"fmt"

	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
)

// adviceTokens is the longest answer the advisor may write.
const adviceTokens = 16000

// advisor asks the advisor list, once and without tools, for an answer of a person's session. The team limits how
// many of a person's answers wait for it at once.
type advisor struct {
	s    Service
	who  assistant.Caller
	chat uuid.UUID
	// request is the answer's request, whose helpers share a ceiling of tokens.
	request *int64
}

func (x advisor) Advise(ctx context.Context, question, findings string) (string, error) {
	if err := x.s.helpersLeft(ctx, x.request); err != nil {
		return "", err
	}
	rules, err := x.s.Queries.PilotRules(ctx)
	if err != nil {
		return "", err
	}
	running, err := x.s.Queries.RunningAdvice(ctx, x.who.Person)
	if err != nil {
		return "", err
	}
	if running >= rules.AdvisorAtOnce {
		return "", assistant.Refuse(fmt.Sprintf("%d questions to the advisor already wait for this person, the most at once. Decide yourself, or wait.", running))
	}
	providers, err := x.s.Providers(ctx, TaskAdvisor, "")
	if errors.Is(err, ErrNoModel) {
		return "", assistant.Refuse("No advisor model is set in this team. Decide yourself.")
	}
	if err != nil {
		return "", err
	}
	asking, err := x.s.Begin(ctx, &providers, x.who, Request{Kind: KindAdvice, Chat: x.chat, ModelList: TaskAdvisor})
	if err != nil {
		return "", err
	}
	answer, err := providers.Complete(ctx, assistant.Request{System: assistant.AdvisorSystem, Prompt: assistant.AdvicePrompt(question, findings), MaxTokens: adviceTokens})
	asking.End(ctx, Ended(err))
	if err != nil {
		// What went wrong is a reason for the main model, which then decides alone.
		var refusal Refusal
		if errors.As(completeProblem(KindAdvice, err), &refusal) {
			return "", assistant.Refuse(refusal.Message + " Decide yourself.")
		}
		return "", err
	}
	return answer.Text, nil
}

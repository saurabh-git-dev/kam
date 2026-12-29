package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// The main model asks the advisor for a plan or a judgement on a hard question. The advisor gets only what the main
// model gives it, has no tools and never talks to the person; the main model keeps the conversation.

// Advisor answers the main model's questions. Nil where no advisor may be asked.
type Advisor interface {
	Advise(ctx context.Context, question, findings string) (string, error)
}

// AdvisorSystem is what the advisor is told.
const AdvisorSystem = "You advise Pilot, the assistant of a team's work tracker, on a hard question. You see only the question and " +
	"the findings Pilot gives you; you have no tools and do not talk to the person. Weigh the findings, say what they " +
	"support and what they do not, and answer with a clear plan or judgement and the reasons for it. Name what is " +
	"missing or uncertain, and what Pilot should check before it acts. Be brief and concrete; cite the findings by " +
	"their keys or files."

// adviceTitle comes before the advisor's answer in the tool's result.
const adviceTitle = "The advisor's answer:\n\n"

// adviceLimit is how long a question or the findings given to the advisor may be, in characters.
const adviceLimit = 60_000

var askAdvisor = Tool{Name: "ask_advisor", Description: "Ask the advisor, a stronger model, for a plan or a judgement on a hard question: weighing many findings, a plan with several steps, or two readings that both matter. It has no tools and sees only what you give it, so give it the question and the findings with their sources. You keep the conversation: answer the person yourself with its advice. Not for simple questions.",
	Properties: map[string]any{"question": text("What to decide or plan, complete in itself"),
		"findings": text("What you found that bears on it, with work item keys, files and lines")},
	Required: []string{"question", "findings"}, run: adviseTool}

func adviseTool(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Question, Findings string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if who.Advise == nil {
		return "", inputError("No advisor can be asked here. Decide yourself.")
	}
	question, findings := strings.TrimSpace(input.Question), strings.TrimSpace(input.Findings)
	for _, part := range []string{question, findings} {
		if part == "" || utf8.RuneCountInString(part) > adviceLimit || strings.ContainsRune(part, 0) {
			return "", inputError("Give the question and the findings, each in 1 to 60000 characters.")
		}
	}
	advice, err := who.Advise.Advise(ctx, question, findings)
	if err != nil {
		return "", err
	}
	return adviceTitle + advice, nil
}

// AdvicePrompt is what the advisor reads.
func AdvicePrompt(question, findings string) string {
	return "Question:\n" + question + "\n\nFindings:\n" + findings
}

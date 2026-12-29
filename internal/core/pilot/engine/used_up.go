package engine

import (
	"slices"

	"kam/internal/contracts/points/inference"
)

// usedUp tells the model, in the turn where its lookups end, why it gets no more tools.
const usedUp = "Your lookups for this question are used up, so no tool runs any more. Write your answer now: what you found, with its sources, and what you could not read."

// usedUpCard is usedUp for an answer that may still prepare the card of its plan.
const usedUpCard = "Your lookups for this question are used up. You may still prepare the card of your plan; then write your answer: what you found, with its sources, and what you could not read."

// askFindings asks once more after an answer that ended without words although it only looked things up.
const askFindings = "Your last reply had no words. Write your answer now: what you found in your lookups, with its sources, and what you could not read."

// UsedUp is the message with the results of the last lookups, telling the model that its lookups are used up. card
// says that it may still prepare a plan's card.
func UsedUp(results Message, card bool) Message {
	if card {
		return withText(results, usedUpCard)
	}
	return withText(results, usedUp)
}

// AskFindings is the message with the results of the last lookups, asking for the findings after an empty reply.
func AskFindings(results Message) Message { return withText(results, askFindings) }

// withText adds a text to a message of the person, such as one with the results of lookups. Only the model reads it.
func withText(message Message, text string) Message {
	blocks, err := inference.Unpack(message.Content)
	if err != nil || message.Role != "user" {
		return message
	}
	return Message{Role: message.Role, Content: pack(append(blocks, inference.TextBlock(text))...)}
}

// readOnly are the tools that only read, whatever they are given.
var readOnly = func() []string {
	var names []string
	// Notes are the session's own working state.
	for _, tool := range slices.Concat(lookups, []Tool{listComments, getComment, listActivities, listReminders, listInbox, worldTime}, sourceTools, sessionTools, noteTools) {
		names = append(names, tool.Name)
	}
	return append(names, "search_memories", "list_sub_sessions", "check_sub_session", "read_sub_session", "collect", kindTool)
}()

// OnlyLooked reports whether these calls only read: an answer after them that has no words says nothing.
func OnlyLooked(calls []Call) bool {
	return len(calls) > 0 && !slices.ContainsFunc(calls, func(call Call) bool { return !slices.Contains(readOnly, call.Name) })
}

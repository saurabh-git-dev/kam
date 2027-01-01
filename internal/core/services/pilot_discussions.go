package services

import (
	"context"
	"strings"

	"kam/internal/core/discussions"
	"kam/internal/core/pilot/engine"

	"github.com/google/uuid"
)

// pilotDiscussions hands Pilot the stored messages of chat channels, through what core/discussions offers other
// areas: always for one person, and only in the channels that person is a member of.
type pilotDiscussions struct {
	discussions discussions.Service
}

func (p pilotDiscussions) Search(ctx context.Context, person uuid.UUID, search engine.DiscussionSearch) ([]engine.DiscussionMessage, error) {
	found, err := p.discussions.Search(ctx, person, discussions.Search(search))
	return pilotMessages(found), err
}

func (p pilotDiscussions) Read(ctx context.Context, person uuid.UUID, reading engine.DiscussionReading) ([]engine.DiscussionMessage, bool, error) {
	found, more, err := p.discussions.Read(ctx, person, discussions.Reading(reading))
	return pilotMessages(found), more, err
}

func (p pilotDiscussions) Channels(ctx context.Context, person uuid.UUID) ([]engine.DiscussionChannel, error) {
	readable, err := p.discussions.ReadableChannels(ctx, person)
	channels := make([]engine.DiscussionChannel, len(readable))
	for i, one := range readable {
		channels[i] = engine.DiscussionChannel{ID: one.ID, Name: one.Name, Archived: one.Archived}
	}
	return channels, err
}

func pilotMessages(found []discussions.FoundMessage) []engine.DiscussionMessage {
	messages := make([]engine.DiscussionMessage, len(found))
	for i, one := range found {
		messages[i] = engine.DiscussionMessage{ChannelID: one.ChannelID, ChannelName: one.ChannelName, Source: one.Source, ChannelKey: one.ChannelKey, Thread: one.Thread,
			Author: one.Message.Author.Name, AuthorKind: one.Message.Author.Kind, Text: withFileNames(one.Message.Text, one.FileNames), SentAt: one.Message.SentAt,
			Edited: one.Message.EditedAt != nil, URL: one.Message.URL}
	}
	return messages
}

// withFileNames is the text of a message with the names of its files below it: all Pilot reads of them.
func withFileNames(text string, names []string) string {
	if len(names) == 0 {
		return text
	}
	label := "Files: "
	if len(names) == 1 {
		label = "File: "
	}
	return strings.TrimPrefix(text+"\n\n"+label+strings.Join(names, ", "), "\n\n")
}

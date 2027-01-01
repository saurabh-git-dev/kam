package slack

import (
	"context"
	"encoding/json"
	"errors"

	"kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

// pilotFiles are the files of a Slack message as Pilot takes them, also those Slack has no content of, so that Pilot
// can say so.
func pilotFiles(files []slackFile) []pilot.File {
	var found []pilot.File
	for _, file := range messageFiles(files) {
		if len(found) == slackFileLimit {
			break
		}
		found = append(found, pilot.File{Key: file.Key, Name: file.Name, MediaType: file.MediaType, Size: file.Size, Gone: file.Gone})
	}
	return found
}

// openPilotFile opens a file of a message to Pilot with the bot token. Slack knows a file by its ID alone.
func openPilotFile(p *provider.Plug) func(context.Context, json.RawMessage, string) (pilot.FileContent, error) {
	h := NewService(p)
	return func(ctx context.Context, _ json.RawMessage, key string) (pilot.FileContent, error) {
		reader, err := h.reader(ctx)
		if err != nil {
			return pilot.FileContent{}, err
		}
		return reader.pilotFile(ctx, key)
	}
}

func (r workspaceReader) pilotFile(ctx context.Context, id string) (pilot.FileContent, error) {
	file, err := r.file(ctx, id)
	if refused, ok := errors.AsType[kit.APIError](err); ok && refused == "missing_scope" {
		return pilot.FileContent{NotAllowed: true}, nil
	}
	return pilot.FileContent{Content: file.Content, Gone: file.Gone, Wait: file.Wait}, err
}

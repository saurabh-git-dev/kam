package slack

import (
	"context"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

// messageFiles are the files of a Slack message as core takes them.
func messageFiles(files []slackFile) []host.DiscussionFile {
	var found []host.DiscussionFile
	for _, file := range files {
		if !slackFileID.MatchString(file.ID) {
			continue
		}
		name := file.Name
		if name == "" {
			name = file.Title
		}
		found = append(found, host.DiscussionFile{Key: file.ID, Name: name, Size: file.Size, MediaType: file.MimeType, Gone: !file.inSlack()})
	}
	return found
}

// messageFile opens a file of a message with the bot token. Slack knows a file by its ID alone.
func messageFile(p *provider.Plug) func(context.Context, host.DiscussionPlace, string) (discussion.File, error) {
	h := NewService(p)
	return func(ctx context.Context, _ host.DiscussionPlace, key string) (discussion.File, error) {
		reader, err := h.reader(ctx)
		if err != nil {
			return discussion.File{}, err
		}
		return reader.file(ctx, key)
	}
}

func (r workspaceReader) file(ctx context.Context, id string) (discussion.File, error) {
	info, err := readFileInfo(ctx, r.token, id)
	if slackFileGone(err) || err == nil && info.address() == "" {
		return discussion.File{Gone: true}, nil
	}
	var file discussion.File
	if err == nil {
		file.Content, err = openSlackFile(ctx, r.token, info.address(), info.MimeType)
	}
	if kit.RateLimited(err) {
		return discussion.File{Wait: slackWait}, nil
	}
	return file, err
}

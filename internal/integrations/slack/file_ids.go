package slack

import (
	"context"
	"regexp"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The files of a message that people save as work, and how they are queued.

// Slack files are attached only when someone saves the message they belong to. Slack waits three seconds for an
// answer, so the click stores the file IDs and the Slack provider fetches the files afterwards.
const slackFileLimit = 10 // Files from one message or discussion.

// DescriptionLimit is the longest description, and the longest quote in one.

var slackFileID = regexp.MustCompile(`^F[A-Z0-9]{3,31}$`)

type slackFile struct {
	ID   string `json:"id"`
	Mode string `json:"mode"`
}

// FileIDs picks the files kam can keep. Deleted files and links to other services have no content in Slack.
func (h Hub) FileIDs(files []slackFile) []string {
	if !h.core.StoresFiles() {
		return nil
	}
	var ids []string
	for _, file := range files {
		if file.Mode != "tombstone" && file.Mode != "hidden_by_limit" && file.Mode != "external" {
			ids = append(ids, file.ID)
		}
	}
	return ValidFiles(ids)
}

func ValidFiles(ids []string) []string {
	var valid []string
	for _, id := range uniqueStrings(ids) {
		if slackFileID.MatchString(id) && len(valid) < slackFileLimit {
			valid = append(valid, id)
		}
	}
	return valid
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	unique := []string{}
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			unique = append(unique, value)
		}
	}
	return unique
}

// queueSlackFiles queues the files for the Slack provider's file work, while the person may edit the item.
func (h Hub) queueSlackFiles(ctx context.Context, tx pgx.Tx, actor uuid.UUID, item uuid.UUID, comment int64, files []string) error {
	if len(files) == 0 {
		return nil
	}
	if can, err := h.core.CanEdit(ctx, tx, actor, item); err != nil || !can {
		return err
	}
	var linked *int64
	if comment != 0 {
		linked = &comment
	}
	return h.store.WithTx(tx).QueueSlackFiles(ctx, queries.QueueSlackFilesParams{Actor: actor, ItemID: item,
		CommentID: linked, Files: files})
}

func FilesNote(files []string) string {
	if len(files) == 0 {
		return ""
	}
	return " Attaching " + support.Plural(len(files), "file") + "."
}

// slackFilesChoice lets the sender leave the files out of a form.
func slackFilesChoice(files []string) support.H {
	option := Option("on", "Attach "+support.Plural(len(files), "file")+" from Slack")
	return support.H{"type": "input", "block_id": "files", "optional": true, "label": kit.Plain("Files"),
		"hint":    kit.Plain("Everyone with access to the project can open them."),
		"element": support.H{"type": "checkboxes", "action_id": "files", "options": []support.H{option}, "initial_options": []support.H{option}}}
}

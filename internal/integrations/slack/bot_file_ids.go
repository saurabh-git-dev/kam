package slack

import (
	"context"
	"regexp"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// Slack files are attached only when someone saves the message they belong to. Slack waits three seconds for an
// answer, so the click stores the file IDs and the Slack provider fetches the files afterwards.
const slackFileLimit = 10 // Files from one message or discussion.

var slackFileID = regexp.MustCompile(`^F[A-Z0-9]{3,31}$`)

type slackFile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	Size     int64  `json:"size"`
	Mode     string `json:"mode"`
	MimeType string `json:"mimetype"`
}

// inSlack says whether Slack has the content of the file: not of a deleted one, one past the limit of a free
// workspace, or a link to another service.
func (file slackFile) inSlack() bool {
	return file.Mode != "tombstone" && file.Mode != "hidden_by_limit" && file.Mode != "external"
}

// FileIDs picks the files kam can keep.
func (h Service) FileIDs(files []slackFile) []string {
	if !h.files.StoresFiles() {
		return nil
	}
	var ids []string
	for _, file := range files {
		if file.inSlack() {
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
func (h Service) queueSlackFiles(ctx context.Context, work host.Tx, actor uuid.UUID, item uuid.UUID, comment int64, files []string) error {
	tx := work.Tx()
	if len(files) == 0 {
		return nil
	}
	if can, err := work.As(actor).Items.CanEdit(ctx, item); err != nil || !can {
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

func slackFilesChoice(files []string) support.H {
	option := Option("on", "Attach "+support.Plural(len(files), "file")+" from Slack")
	return support.H{"type": "input", "block_id": "files", "optional": true, "label": kit.Plain("Files"),
		"hint":    kit.Plain("Everyone with access to the project can open them."),
		"element": support.H{"type": "checkboxes", "action_id": "files", "options": []support.H{option}, "initial_options": []support.H{option}}}
}

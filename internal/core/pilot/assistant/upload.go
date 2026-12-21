package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"kam/internal/core/files"
	"kam/internal/platform/product"
)

// The bytes of a file never pass through the model: the agent sends them itself, to an address that takes one file.
var uploadFile = Change{Right: "items.write", Tool: Tool{Name: "upload_file",
	Description: "Get a one-time address that takes one file from the person's computer, with a curl command to send it. The answer to that command has the file's ID, for files of create_items, update_items and comment_on_item. Only when the person asks to attach a file.",
	Properties: map[string]any{"name": text("The file's name, such as report.pdf, without folders"),
		"size": map[string]any{"type": "integer", "minimum": 0, "description": "Its exact size in bytes"}},
	Required: []string{"name", "size"}, run: reserveUpload}}

func reserveUpload(_ context.Context, _ Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Name string
		Size *int64
	}
	if err := readSuggestions(raw, &input); err != nil {
		return "", err
	}
	if who.Upload == nil {
		return "", inputError("This " + product.Name + " has no file storage set up, so it takes no files. Tell the person.")
	}
	name := strings.TrimSpace(input.Name)
	if !files.ValidFileName(name) {
		return "", inputError("Give the file's name without folders, in up to 200 characters.")
	}
	if input.Size == nil || *input.Size < 0 {
		return "", inputError("Give the file's exact size in bytes.")
	}
	if *input.Size > files.AttachmentLimit {
		return "", inputError(fmt.Sprintf("A file can have up to %d MB.", files.AttachmentLimit/1_000_000))
	}
	address, err := who.Upload(name, *input.Size)
	if err != nil {
		return "", err
	}
	// -g, because curl reads brackets in a path as a pattern.
	return fmt.Sprintf(`Send the file within %d minutes. Put its path in place of PATH:

curl -sS -g -X POST -T "PATH" "%s"

In PowerShell, write curl.exe instead of curl. The address is a secret, takes one file of exactly %d bytes, and works once. If the send fails, run the command again.
The answer is JSON with the file's ID: {"id":"…"}. Put that ID in files of create_items, update_items or comment_on_item. To show the file inside the text of a comment or description, write ![name](file:ID) there instead, with the ! for every kind of file. A file that is on no work item after 24 hours is deleted.
`, int(files.UploadTime.Minutes()), address, *input.Size), nil
}

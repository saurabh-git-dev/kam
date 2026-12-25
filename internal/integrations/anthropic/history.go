package anthropic

import (
	"bytes"
	"encoding/json"
	"strings"

	"kam/internal/contracts/inference"
)

// ownPrefix starts the ID of every lookup that Claude ran on the web.
const ownPrefix = "srvtoolu_"

// ownWeb keeps the web lookups of a saved message that Claude ran, and turns those of another provider into a note of
// what they did, because Claude refuses results it did not find itself. Most messages are sent as they are.
func ownWeb(content json.RawMessage) (json.RawMessage, error) {
	if !bytes.Contains(content, []byte(`"server_tool_use"`)) {
		return content, nil
	}
	var blocks []json.RawMessage
	if err := json.Unmarshal(content, &blocks); err != nil {
		return nil, err
	}
	kept := make([]any, 0, len(blocks))
	changed := false
	for _, raw := range blocks {
		var web inference.WebBlock
		_ = json.Unmarshal(raw, &web)
		id := web.ID
		if inference.AnswersWeb(web.Type) {
			id = web.ToolUseID
		}
		switch {
		case !web.OnWeb() && !inference.AnswersWeb(web.Type), strings.HasPrefix(id, ownPrefix):
			kept = append(kept, raw)
		case web.OnWeb():
			changed = true
			kept = append(kept, inference.Part{Type: "text", Text: web.Note()})
		default:
			changed = true
		}
	}
	if !changed {
		return content, nil
	}
	return json.Marshal(kept)
}

// Package trello imports the cards of a Trello board from its JSON export, which the admin uploads.
package trello

import (
	"bytes"
	"encoding/json"

	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/provider"
)

const Kind = "trello"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Trello", Points: []string{importer.Importers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	importer.Importers.Implement(Kind, importer.Importer{Name: "Trello", File: true, Reads: reads, Open: open})
	return nil
}

// reads takes the JSON of a board, which has its cards and lists.
func reads(_ string, data []byte) bool {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return false
	}
	var board struct {
		Cards, Lists *json.RawMessage
	}
	return json.Unmarshal(data, &board) == nil && board.Cards != nil && board.Lists != nil
}

func open(r importer.Request) (importer.Source, error) {
	if len(r.File) == 0 {
		return nil, importer.Problem("Choose the JSON file that Trello exported.")
	}
	return NewTrello(r.File, importer.Options{OnlyOpen: r.OnlyOpen, NoComments: r.NoComments, Archived: r.Archived}), nil
}

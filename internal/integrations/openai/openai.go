// Package openai answers Pilot with the Responses API of OpenAI, which has its web search. It lists models and checks
// keys as other services of the Chat Completions format do.
package openai

import (
	"context"
	_ "embed"

	"kam/internal/contracts/points/ai"
	"kam/internal/contracts/provider"
	"kam/internal/libs/openaicompat"
)

const kind = "openai"

//go:embed models.json
var models []byte

type Provider struct{ openaicompat.Adapter }

func New() Provider {
	return Provider{openaicompat.Adapter{Address: "https://api.openai.com/v1", Catalog: ai.ReadDefaults(models)}}
}

func (Provider) Kind() string { return kind }

// usualReads are the files that OpenAI's models read, the same for each of the defaults.
var usualReads = ai.ReadDefaults(models)[0].Reads

// Models lists the models of the key. OpenAI's list does not say what each of them reads.
func (p Provider) Models(ctx context.Context, s ai.Settings) ([]ai.ModelInfo, error) {
	list, err := p.Adapter.Models(ctx, s)
	for i := range list {
		list[i].Reads = usualReads
	}
	return list, err
}

func (Provider) About() provider.About {
	return provider.About{Name: "OpenAI", Points: []string{ai.Models.Name}}
}

func (p Provider) Register(*provider.Plug) error {
	ai.Models.Implement(kind, p)
	return nil
}

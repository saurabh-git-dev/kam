// Package openai answers Pilot with the Responses API of OpenAI, which has its web search. It lists models and checks
// keys as other services of the Chat Completions format do.
package openai

import (
	_ "embed"

	"kam/internal/contracts/points/inference"
	"kam/internal/contracts/provider"
	"kam/internal/libs/openaicompat"
)

const kind = "openai"

//go:embed models.json
var models []byte

type Provider struct{ openaicompat.Adapter }

func New() Provider {
	return Provider{openaicompat.Adapter{Address: "https://api.openai.com/v1", Catalog: inference.ReadDefaults(models)}}
}

func (Provider) Kind() string { return kind }

func (Provider) About() provider.About {
	return provider.About{Name: "OpenAI", Points: []string{inference.Models.Name}}
}

func (p Provider) Register(*provider.Plug) error {
	inference.Models.Implement(kind, p)
	return nil
}

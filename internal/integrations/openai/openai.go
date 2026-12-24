// Package openai answers Pilot with the API of OpenAI, in the Chat Completions format.
package openai

import (
	_ "embed"

	"kam/internal/contracts/inference"
	"kam/internal/contracts/provider"
	"kam/internal/libs/openaicompat"
)

const kind = "openai"

//go:embed models.json
var models []byte

type Provider struct{ openaicompat.Adapter }

func New() Provider {
	return Provider{openaicompat.Adapter{Address: "https://api.openai.com/v1", Limit: func(body map[string]any, limit int64) {
		// It keeps nothing of the request.
		body["max_completion_tokens"], body["store"] = limit, false
	}, Catalog: inference.ReadDefaults(models)}}
}

func (Provider) Kind() string { return kind }

func (Provider) About() provider.About {
	return provider.About{Name: "OpenAI", Points: []string{inference.Models.Name}}
}

func (p Provider) Register(*provider.Plug) error {
	inference.Models.Implement(kind, p)
	return nil
}

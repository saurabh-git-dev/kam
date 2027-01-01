// Package gemini answers Pilot with the Gemini API of Google, with a key of that API. It knows nothing of Vertex AI,
// which signs in with a service account.
package gemini

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"kam/internal/contracts/points/ai"
	"kam/internal/contracts/provider"
)

const kind = "gemini"

const address = "https://generativelanguage.googleapis.com/v1beta"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Google Gemini", Points: []string{ai.Models.Name}}
}

func (p Provider) Register(*provider.Plug) error {
	ai.Models.Implement(kind, p)
	return nil
}

//go:embed models.json
var models []byte

func (Provider) Defaults() []ai.ModelInfo { return ai.ReadDefaults(models) }

// usualReads are the files that Gemini's models read, the same for each of the defaults.
var usualReads = ai.ReadDefaults(models)[0].Reads

// send makes a request with the key in a header, so that it is in no address that gets logged, and turns an answer
// other than 200 into an error.
func send(ctx context.Context, s ai.Settings, method, path string, body any) (*http.Response, error) {
	var raw io.Reader
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		raw = bytes.NewReader(text)
	}
	req, err := http.NewRequestWithContext(ctx, method, address+path, raw)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-goog-api-key", s.Key)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if s.HTTP != nil {
		client.Transport = s.HTTP.Transport
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == 200 {
		return res, nil
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	return nil, refusal(res.StatusCode, string(text))
}

// refusal is the error of an answer that says no. Google answers a wrong key with 400 and says so in the details.
func refusal(status int, text string) error {
	failure := &ai.APIError{Status: status, Text: text}
	wrongKey := status == 401 || status == 403 || status == 400 && strings.Contains(text, "API_KEY_INVALID")
	if wrongKey && ai.Failure(failure) != "balance" {
		return ai.ErrKey
	}
	return failure
}

// Check asks for the model, or for the first of the list when none is named. Neither uses tokens.
func (Provider) Check(ctx context.Context, s ai.Settings) error {
	path := "/models?pageSize=1"
	if s.Model != "" {
		path = "/models/" + url.PathEscape(s.Model)
	}
	res, err := send(ctx, s, "GET", path, nil)
	if err != nil {
		if ai.Failure(err) == "model" {
			return ai.ErrModel
		}
		return err
	}
	return res.Body.Close()
}

// listed is one model as the API lists it.
type listed struct {
	Name, DisplayName                 string
	InputTokenLimit, OutputTokenLimit *int32
	SupportedGenerationMethods        []string
}

// Models are the ones the key can ask for an answer, with the limits Google gives. It gives no prices.
func (Provider) Models(ctx context.Context, s ai.Settings) ([]ai.ModelInfo, error) {
	list := []ai.ModelInfo{}
	// The list is a few pages long. The limit only stops an answer that never ends.
	for page, token := 0, ""; page < 20; page++ {
		res, err := send(ctx, s, "GET", "/models?pageSize=1000"+token, nil)
		if err != nil {
			return nil, err
		}
		var got struct {
			Models        []listed
			NextPageToken string
		}
		err = json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&got)
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, one := range got.Models {
			if slices.Contains(one.SupportedGenerationMethods, "generateContent") {
				list = append(list, ai.ModelInfo{ID: strings.TrimPrefix(one.Name, "models/"), Name: one.DisplayName,
					MaxInputTokens: one.InputTokenLimit, MaxOutputTokens: one.OutputTokenLimit, Reads: usualReads})
			}
		}
		if got.NextPageToken == "" {
			break
		}
		token = "&pageToken=" + url.QueryEscape(got.NextPageToken)
	}
	slices.SortFunc(list, func(x, y ai.ModelInfo) int { return strings.Compare(x.ID, y.ID) })
	return list, nil
}

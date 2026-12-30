package slack

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"

	"kam/internal/platform/product"

	"github.com/google/uuid"
)

var (
	ErrListUnknownStatus = errors.New("That status isn't available in your " + product.Name + " projects. Use a status name such as `status:\"In Progress\"`.")
	ErrListAmbiguous     = errors.New("Choose one status for the list. Use `status:` to specify it explicitly.")
	ErrListMissing       = errors.New("Enter a name after `status:`, `module:`, or `cycle:`.")
	ErrListQuotes        = errors.New("Close the double quote around the filter name.")
)

type slackListFilters struct {
	Status string   `json:"status,omitempty"`
	Module string   `json:"module,omitempty"`
	Cycle  string   `json:"cycle,omitempty"`
	Hints  []string `json:"hints,omitempty"`
}

type slackFilterCandidate struct {
	name, display, kind string
	next                int
}

func slackListWords(input string) ([]string, error) {
	var words []string
	var word strings.Builder
	quoted := false
	for _, r := range input {
		switch {
		case r == '"' || r == '“' || r == '”':
			quoted = !quoted
		case !quoted && (unicode.IsSpace(r) || r == ','):
			if word.Len() > 0 {
				words = append(words, word.String())
				word.Reset()
			}
		default:
			word.WriteRune(r)
		}
	}
	if quoted {
		return nil, ErrListQuotes
	}
	if word.Len() > 0 {
		words = append(words, word.String())
	}
	return words, nil
}

func slackFilterQualifier(word string) (string, string) {
	key, value, ok := strings.Cut(word, ":")
	key = strings.ToLower(key)
	if ok && (key == "status" || key == "module" || key == "cycle") {
		return key, value
	}
	return "", word
}

func slackListCandidates(words []string) ([][]slackFilterCandidate, []string) {
	byStart := make([][]slackFilterCandidate, len(words))
	var names []string
	seen := map[string]bool{}
	for start, word := range words {
		kind, value := slackFilterQualifier(word)
		for end := start; end < len(words); end++ {
			if end > start {
				if nextKind, _ := slackFilterQualifier(words[end]); nextKind != "" {
					break
				}
				value += " " + words[end]
			}
			display := strings.Join(strings.Fields(value), " ")
			if display == "" {
				continue
			}
			name := strings.ToLower(display)
			byStart[start] = append(byStart[start], slackFilterCandidate{name: name, display: display, kind: kind, next: end + 1})
			if !seen[name] {
				names = append(names, name)
				seen[name] = true
			}
		}
	}
	return byStart, names
}

func (h Service) ResolveListFilters(ctx context.Context, input string, actor uuid.UUID) (slackListFilters, error) {
	words, err := slackListWords(input)
	if err != nil || len(words) == 0 {
		return slackListFilters{}, err
	}
	candidates, names := slackListCandidates(words)
	if len(names) == 0 {
		return slackListFilters{}, ErrListMissing
	}
	options, err := h.as(actor).Items.ListNames(ctx, names)
	if err != nil {
		return slackListFilters{}, err
	}
	byName := map[string][]string{}
	for _, option := range options {
		byName[option.Name] = append(byName[option.Name], option.Kind)
	}
	return matchSlackListFilters(words, candidates, byName)
}

func matchSlackListFilters(words []string, candidates [][]slackFilterCandidate, byName map[string][]string) (slackListFilters, error) {
	var filters slackListFilters
	var explicitStatus bool
	for _, word := range words {
		kind, _ := slackFilterQualifier(word)
		if kind == "status" {
			if explicitStatus {
				return filters, ErrListAmbiguous
			}
			explicitStatus = true
		}
	}
	for start := 0; start < len(words); {
		kind, _ := slackFilterQualifier(words[start])
		choices := candidates[start]
		if len(choices) == 0 {
			return filters, ErrListMissing
		}
		// Exact status names win over module or cycle names unless a qualifier says otherwise.
		if kind == "status" || kind == "" && !explicitStatus {
			if status, ok := longestSlackListMatch(choices, byName, "status"); ok {
				if filters.Status != "" {
					return filters, ErrListAmbiguous
				}
				filters.Status = status.display
				start = status.next
				continue
			}
			if kind == "status" {
				return filters, ErrListUnknownStatus
			}
		}
		chosen, ok := longestSlackListMatch(choices, byName, kind)
		if !ok {
			chosen = choices[0]
		}
		switch kind {
		case "module":
			if filters.Module == "" {
				filters.Module = chosen.display
			} else {
				filters.Hints = append(filters.Hints, chosen.display)
			}
		case "cycle":
			if filters.Cycle == "" {
				filters.Cycle = chosen.display
			} else {
				filters.Hints = append(filters.Hints, chosen.display)
			}
		default:
			filters.Hints = append(filters.Hints, chosen.display)
		}
		start = chosen.next
	}
	return filters, nil
}

func longestSlackListMatch(candidates []slackFilterCandidate, byName map[string][]string, kind string) (slackFilterCandidate, bool) {
	for _, candidate := range slices.Backward(candidates) {

		known := byName[candidate.name]
		if kind == "" && (slices.Contains(known, "module") || slices.Contains(known, "cycle")) || kind != "" && slices.Contains(known, kind) {
			return candidate, true
		}
	}
	return slackFilterCandidate{}, false
}

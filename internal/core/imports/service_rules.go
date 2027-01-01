package imports

import (
	"slices"
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"

	"github.com/google/uuid"
)

// Suggest picks a project status for each status of the source: the one with the same name or alias, else the first
// of the same kind, else the first not started one.
func Suggest(found []importer.Item, states []queries.ImportStatesRow) []StatusChoice {
	out := []StatusChoice{}
	at := map[string]int{}
	for _, item := range found {
		if i, ok := at[item.Status.Name]; ok {
			out[i].Count++
			continue
		}
		at[item.Status.Name] = len(out)
		state, guessed := suggestState(item.Status, states)
		out = append(out, StatusChoice{Name: item.Status.Name, Kind: item.Status.Kind, Count: 1, State: state.String(), Guessed: guessed})
	}
	return out
}

func suggestState(st importer.Status, states []queries.ImportStatesRow) (state uuid.UUID, guessed bool) {
	name := strings.ToLower(strings.TrimSpace(st.Name))
	alias := func(s queries.ImportStatesRow) bool {
		return slices.ContainsFunc(s.Aliases, func(a string) bool { return strings.ToLower(a) == name })
	}
	// The same name first, then an alias of the same kind: "In Progress" may have the alias "open" for pull requests,
	// which is not where an open issue belongs.
	for _, s := range states {
		if strings.ToLower(s.Name) == name {
			return s.ID, false
		}
	}
	for _, s := range states {
		if alias(s) && (st.Kind == "" || s.StateGroup == st.Kind) {
			return s.ID, false
		}
	}
	if st.Kind == "" {
		for _, s := range states {
			if alias(s) {
				return s.ID, false
			}
		}
	}
	for _, kind := range []string{st.Kind, "unstarted", "backlog"} {
		for _, s := range states {
			if s.StateGroup == kind {
				return s.ID, true
			}
		}
	}
	return states[0].ID, true
}

// matcher finds a person of the source in the project by email, then by login at the code host, then by name when only
// one person has it.
func matcher(people []queries.ImportPeopleRow) func(importer.Person) (uuid.UUID, bool) {
	byEmail, byLogin, byName := map[string]uuid.UUID{}, map[string]uuid.UUID{}, map[string]uuid.UUID{}
	for _, p := range people {
		byEmail[strings.ToLower(p.Email)] = p.ID
		if p.Login != "" {
			byLogin[strings.ToLower(p.Login)] = p.ID
		}
		if name := plainName(p.Name); name != "" {
			if other, taken := byName[name]; taken && other != p.ID {
				byName[name] = uuid.Nil
			} else {
				byName[name] = p.ID
			}
		}
	}
	return func(p importer.Person) (uuid.UUID, bool) {
		if p.Email != "" {
			if id, ok := byEmail[strings.ToLower(strings.TrimSpace(p.Email))]; ok {
				return id, true
			}
		}
		if p.Login != "" {
			if id, ok := byLogin[strings.ToLower(p.Login)]; ok {
				return id, true
			}
		}
		id := byName[plainName(p.Name)]
		return id, id != uuid.Nil
	}
}

func plainName(name string) string { return strings.ToLower(strings.Join(strings.Fields(name), " ")) }

func label(p importer.Person) string {
	switch {
	case p.Name != "" && p.Email != "" && p.Name != p.Email:
		return p.Name + " <" + p.Email + ">"
	case p.Name != "":
		return p.Name
	case p.Email != "":
		return p.Email
	default:
		return p.Login
	}
}

// personName is how the preview and the choices name someone of the source.
func personName(p importer.Person) string { return orName(excerpt(label(p), 250)) }

package base

import (
	"reflect"
	"strings"

	"kam/internal/contracts/auth"
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/icon"
	"kam/internal/contracts/inference"
)

// lists are the values that an enum tag names with @, such as enum:"github,@codehost". They come from the registries,
// so a new kind of host needs no change to the tags.
var lists = map[string]func() []string{
	// Every kind of host that connects with a token.
	"codehost": codehost.Kinds,
	// Every provider of AI models.
	"inference": func() []string {
		var kinds []string
		for _, one := range inference.Models.All() {
			kinds = append(kinds, one.Kind)
		}
		return kinds
	},
	// Every icon of statuses, labels, views and their columns.
	"icon": icon.Names,
	// Every family of sign-in providers.
	"signin": auth.Kinds,
	// The families of those hosts, which is what the pages of Integrations show.
	"codehost-family": func() []string {
		var names []string
		for _, f := range codehost.Connected() {
			names = append(names, f.Name())
		}
		return names
	},
}

func enumOf(field reflect.StructField) string {
	tag := field.Tag.Get("enum")
	if tag == "" {
		return ""
	}
	return strings.Join(EnumValues(tag), ",")
}

// EnumValues reads an enum tag: its values, with each @name replaced by the values of that list.
func EnumValues(tag string) []string {
	var values []string
	for one := range strings.SplitSeq(tag, ",") {
		if name, ok := strings.CutPrefix(one, "@"); ok {
			list, known := lists[name]
			if !known {
				panic("enum: no list named " + name)
			}
			values = append(values, list()...)
			continue
		}
		values = append(values, one)
	}
	return values
}

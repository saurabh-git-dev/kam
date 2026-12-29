package base

import (
	"reflect"
	"strings"

	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/auth"
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/points/importer"
	"kam/internal/contracts/points/inference"
)

// lists are the values that an enum tag names with @, such as enum:"draft,@codehost". They come from the registries,
// so a new kind of host needs no change to the tags.
var lists = map[string]func() []string{
	"codehost": codehost.Kinds,
	"inference": func() []string {
		var kinds []string
		for _, one := range inference.Models.All() {
			kinds = append(kinds, one.Kind)
		}
		return kinds
	},
	"icon":   icon.Names,
	"signin": auth.Kinds,
	// The importers whose fields come in a request; one that reads a file gets it as a form.
	"importer": func() []string {
		var kinds []string
		for _, one := range importer.Importers.All() {
			if !one.Impl.File {
				kinds = append(kinds, one.Kind)
			}
		}
		return kinds
	},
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

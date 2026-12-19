package spec

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Validate checks a JSON value, decoded with UseNumber, against a schema, and gives every place where it does not
// fit. It knows the parts of JSON Schema that this package writes: $ref, type, properties, required,
// additionalProperties, items, enum, format and anyOf.
func Validate(value any, schema Schema, components Schema) []string {
	v := validator{components: components}
	v.check("#", value, schema, 0)
	return v.problems
}

type validator struct {
	components Schema
	problems   []string
}

var (
	uuidPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	datePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)
)

func (v *validator) fail(at, format string, args ...any) {
	v.problems = append(v.problems, at+": "+fmt.Sprintf(format, args...))
}

func (v *validator) check(at string, value any, schema Schema, depth int) {
	if depth > 64 {
		return
	}
	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/components/schemas/")
		target, ok := v.components[name].(Schema)
		if !ok {
			v.fail(at, "unknown schema %s", ref)
			return
		}
		v.check(at, value, target, depth+1)
		return
	}
	if options, ok := schema["anyOf"].([]any); ok {
		for _, option := range options {
			inner := validator{components: v.components}
			inner.check(at, value, option.(Schema), depth+1)
			if len(inner.problems) == 0 {
				return
			}
		}
		v.fail(at, "fits none of its forms: %s", short(value))
		return
	}
	if types := typesOf(schema["type"]); len(types) > 0 && !types[kindOf(value)] && !(types["number"] && kindOf(value) == "integer") {
		v.fail(at, "is %s %s, want %s", kindOf(value), short(value), strings.Join(sortedKeys(types), " or "))
		return
	}
	if enum, ok := schema["enum"].([]any); ok {
		found := false
		for _, one := range enum {
			if one == value || (one != nil && value != nil && fmt.Sprint(one) == fmt.Sprint(value)) {
				found = true
			}
		}
		if !found {
			v.fail(at, "%s is not one of %v", short(value), enum)
		}
	}
	switch value := value.(type) {
	case string:
		v.format(at, value, schema["format"])
	case []any:
		if items, ok := schema["items"].(Schema); ok {
			for i, item := range value {
				v.check(fmt.Sprintf("%s/%d", at, i), item, items, depth+1)
			}
		}
	case map[string]any:
		properties, _ := schema["properties"].(Schema)
		for _, name := range asList(schema["required"]) {
			if _, ok := value[name.(string)]; !ok {
				v.fail(at, "lacks %s", name)
			}
		}
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if property, ok := properties[key].(Schema); ok {
				v.check(at+"/"+key, value[key], property, depth+1)
				continue
			}
			switch extra := schema["additionalProperties"].(type) {
			case bool:
				if !extra {
					v.fail(at, "has %s, which is not described", key)
				}
			case Schema:
				v.check(at+"/"+key, value[key], extra, depth+1)
			}
		}
	}
}

func (v *validator) format(at, value string, format any) {
	ok := true
	switch format {
	case "uuid":
		ok = uuidPattern.MatchString(value)
	case "date":
		_, err := time.Parse(time.DateOnly, value)
		ok = datePattern.MatchString(value) && err == nil
	case "date-time":
		_, err := time.Parse(time.RFC3339Nano, value)
		ok = err == nil
	case "email":
		ok = emailPattern.MatchString(value)
	}
	if !ok {
		v.fail(at, "%q is not a %s", value, format)
	}
}

func typesOf(value any) map[string]bool {
	out := map[string]bool{}
	switch value := value.(type) {
	case string:
		out[value] = true
	case []any:
		for _, one := range value {
			out[one.(string)] = true
		}
	}
	return out
}

func kindOf(value any) string {
	switch value := value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case json.Number:
		if strings.ContainsAny(value.String(), ".eE") {
			return "number"
		}
		return "integer"
	case float64:
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", value)
}

func short(value any) string {
	text, _ := json.Marshal(value)
	if len(text) > 60 {
		return string(text[:57]) + "..."
	}
	return string(text)
}

//go:build e2e

package openapi

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

var known = map[string]bool{
	"$ref": true, "additionalProperties": true, "anyOf": true, "contentEncoding": true, "deprecated": true,
	"description": true, "enum": true, "format": true, "items": true, "maxItems": true, "maxLength": true,
	"maxProperties": true, "maximum": true, "minItems": true, "minLength": true, "minimum": true, "properties": true,
	"required": true, "type": true, "title": true,
}

// validate says where value breaks schema, as JSON Pointers into the answer.
func (c *Checker) validate(schema map[string]any, value any, at string) []string {
	if ref, ok := schema["$ref"].(string); ok {
		target := c.pointer(ref)
		if target == nil {
			return []string{at + ": the document has no " + ref}
		}
		return c.validate(target, value, at)
	}
	var problems []string
	for keyword := range schema {
		if !known[keyword] {
			problems = append(problems, at+": the checker doesn't know the keyword "+keyword+"; teach it before relying on it")
		}
	}
	if options, ok := schema["anyOf"].([]any); ok {
		fits := false
		for _, option := range options {
			o, _ := option.(map[string]any)
			if len(c.validate(o, value, at)) == 0 {
				fits = true
				break
			}
		}
		if !fits {
			problems = append(problems, at+": fits none of anyOf")
		}
	}
	if types := typesOf(schema["type"]); len(types) > 0 && !slices.Contains(types, typeOf(value)) &&
		!(typeOf(value) == "integer" && slices.Contains(types, "number")) {
		return append(problems, fmt.Sprintf("%s: is %s, want %s", at, typeOf(value), strings.Join(types, " or ")))
	}
	if allowed, ok := schema["enum"].([]any); ok && !slices.ContainsFunc(allowed, func(one any) bool { return one == value }) {
		problems = append(problems, fmt.Sprintf("%s: %v is not one of %v", at, value, allowed))
	}
	switch v := value.(type) {
	case string:
		problems = append(problems, checkString(schema, v, at)...)
	case float64:
		if minimum, ok := schema["minimum"].(float64); ok && v < minimum {
			problems = append(problems, fmt.Sprintf("%s: %v is under the minimum %v", at, v, minimum))
		}
		if maximum, ok := schema["maximum"].(float64); ok && v > maximum {
			problems = append(problems, fmt.Sprintf("%s: %v is over the maximum %v", at, v, maximum))
		}
	case []any:
		if minimum, ok := schema["minItems"].(float64); ok && float64(len(v)) < minimum {
			problems = append(problems, fmt.Sprintf("%s: %d items, under the minimum %v", at, len(v), minimum))
		}
		if maximum, ok := schema["maxItems"].(float64); ok && float64(len(v)) > maximum {
			problems = append(problems, fmt.Sprintf("%s: %d items, over the maximum %v", at, len(v), maximum))
		}
		if items, ok := schema["items"].(map[string]any); ok {
			for i, one := range v {
				problems = append(problems, c.validate(items, one, fmt.Sprintf("%s/%d", at, i))...)
			}
		}
	case map[string]any:
		problems = append(problems, c.checkObject(schema, v, at)...)
	}
	return problems
}

func (c *Checker) checkObject(schema map[string]any, v map[string]any, at string) []string {
	var problems []string
	properties, _ := schema["properties"].(map[string]any)
	required, _ := schema["required"].([]any)
	for _, name := range required {
		if _, ok := v[name.(string)]; !ok {
			problems = append(problems, at+": "+name.(string)+" is required but missing")
		}
	}
	if maximum, ok := schema["maxProperties"].(float64); ok && float64(len(v)) > maximum {
		problems = append(problems, fmt.Sprintf("%s: %d properties, over the maximum %v", at, len(v), maximum))
	}
	names := make([]string, 0, len(v))
	for name := range v {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		where := at + "/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(name)
		if property, ok := properties[name].(map[string]any); ok {
			problems = append(problems, c.validate(property, v[name], where)...)
			continue
		}
		switch extra := schema["additionalProperties"].(type) {
		case bool:
			if !extra {
				problems = append(problems, where+": is not described")
			}
		case map[string]any:
			problems = append(problems, c.validate(extra, v[name], where)...)
		}
	}
	return problems
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func checkString(schema map[string]any, v, at string) []string {
	var problems []string
	length := float64(utf8.RuneCountInString(v))
	if minimum, ok := schema["minLength"].(float64); ok && length < minimum {
		problems = append(problems, fmt.Sprintf("%s: %v characters, under the minimum %v", at, length, minimum))
	}
	if maximum, ok := schema["maxLength"].(float64); ok && length > maximum {
		problems = append(problems, fmt.Sprintf("%s: %v characters, over the maximum %v", at, length, maximum))
	}
	format, _ := schema["format"].(string)
	wrong := false
	switch format {
	case "uuid":
		wrong = !uuidPattern.MatchString(v)
	case "date":
		_, err := time.Parse("2006-01-02", v)
		wrong = err != nil
	case "date-time":
		_, err := time.Parse(time.RFC3339Nano, v)
		wrong = err != nil
	case "uri":
		u, err := url.Parse(v)
		wrong = err != nil || u.Scheme == ""
	case "":
	default:
		problems = append(problems, at+": the checker doesn't know the format "+format)
	}
	if wrong {
		problems = append(problems, fmt.Sprintf("%s: %q is not a %s", at, v, format))
	}
	return problems
}

func typesOf(t any) []string {
	switch one := t.(type) {
	case string:
		return []string{one}
	case []any:
		var list []string
		for _, each := range one {
			list = append(list, each.(string))
		}
		return list
	}
	return nil
}

func typeOf(v any) string {
	switch n := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case float64:
		if n == math.Trunc(n) {
			return "integer"
		}
		return "number"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return fmt.Sprintf("%T", v)
}

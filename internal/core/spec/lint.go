package spec

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	templateParam = regexp.MustCompile(`\{([^}]+)\}`)
	statusKey     = regexp.MustCompile(`^([1-5][0-9][0-9]|[1-5]XX|default)$`)
	componentName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	knownTypes    = map[string]bool{"string": true, "integer": true, "number": true, "boolean": true, "array": true, "object": true, "null": true}
	methods       = map[string]bool{"get": true, "put": true, "post": true, "delete": true, "options": true, "head": true, "patch": true, "trace": true}
)

// Lint checks the rules of OpenAPI 3.1 that a document made here could break: required members, unique operation
// ids, path parameters that match the path, responses with valid status keys, $refs that lead somewhere, and
// schemas with known types. It gives every broken rule.
func Lint(document Schema) []string {
	var problems []string
	fail := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	if document["openapi"] != "3.1.0" {
		fail("openapi is %v, want 3.1.0", document["openapi"])
	}
	if info, ok := document["info"].(Schema); !ok || info["title"] == nil || info["version"] == nil {
		fail("info needs title and version")
	}
	components, _ := document["components"].(Schema)
	refs := map[string]bool{}
	for kind, group := range components {
		if group, ok := group.(Schema); ok {
			for name := range group {
				if !componentName.MatchString(name) {
					fail("components.%s.%s is not a valid name", kind, name)
				}
				refs["#/components/"+kind+"/"+name] = true
			}
		}
	}
	walkRefs(document, "#", func(at, ref string) {
		if !refs[ref] {
			fail("%s: $ref %s leads nowhere", at, ref)
		}
	})
	if schemas, ok := components["schemas"].(Schema); ok {
		for _, name := range sortedKeys(schemas) {
			lintSchema("#/components/schemas/"+name, schemas[name], fail)
		}
	}
	ids := map[string]string{}
	paths, _ := document["paths"].(Schema)
	for _, path := range sortedKeys(paths) {
		if !strings.HasPrefix(path, "/") {
			fail("path %s must start with /", path)
		}
		inPath := map[string]bool{}
		for _, match := range templateParam.FindAllStringSubmatch(path, -1) {
			inPath[match[1]] = true
		}
		operations, _ := paths[path].(Schema)
		for _, method := range sortedKeys(operations) {
			at := method + " " + path
			if !methods[method] {
				fail("%s: %s is not a method", at, method)
				continue
			}
			op, _ := operations[method].(Schema)
			id, _ := op["operationId"].(string)
			if id == "" {
				fail("%s: no operationId", at)
			} else if other, taken := ids[id]; taken {
				fail("%s: operationId %s is also %s", at, id, other)
			} else {
				ids[id] = at
			}
			declared := map[string]bool{}
			for _, p := range asList(op["parameters"]) {
				param, _ := p.(Schema)
				name, _ := param["name"].(string)
				where, _ := param["in"].(string)
				if declared[where+" "+name] {
					fail("%s: parameter %s is twice", at, name)
				}
				declared[where+" "+name] = true
				if param["schema"] == nil {
					fail("%s: parameter %s has no schema", at, name)
				}
				if where == "path" && (param["required"] != true || !inPath[name]) {
					fail("%s: path parameter %s must be required and in the path", at, name)
				}
			}
			for name := range inPath {
				if !declared["path "+name] {
					fail("%s: path parameter %s is not declared", at, name)
				}
			}
			responses, _ := op["responses"].(Schema)
			if len(responses) == 0 {
				fail("%s: no responses", at)
			}
			for status, response := range responses {
				if !statusKey.MatchString(status) {
					fail("%s: %s is not a status", at, status)
				}
				if r, ok := response.(Schema); ok && r["$ref"] == nil && r["description"] == nil {
					fail("%s: response %s has no description", at, status)
				}
			}
		}
	}
	sort.Strings(problems)
	return problems
}

func lintSchema(at string, value any, fail func(string, ...any)) {
	schema, ok := value.(Schema)
	if !ok {
		return
	}
	for kind := range typesOf(schema["type"]) {
		if !knownTypes[kind] {
			fail("%s: type %s is not a JSON Schema type", at, kind)
		}
	}
	if properties, ok := schema["properties"].(Schema); ok {
		for _, name := range asList(schema["required"]) {
			if _, ok := properties[name.(string)]; !ok {
				fail("%s: %s is required but not a property", at, name)
			}
		}
		for _, name := range sortedKeys(properties) {
			lintSchema(at+"/properties/"+name, properties[name], fail)
		}
	}
	if items, ok := schema["items"]; ok {
		lintSchema(at+"/items", items, fail)
	}
	for _, option := range asList(schema["anyOf"]) {
		lintSchema(at+"/anyOf", option, fail)
	}
}

func walkRefs(value any, at string, found func(at, ref string)) {
	switch value := value.(type) {
	case Schema:
		for _, key := range sortedKeys(value) {
			if key == "$ref" {
				if ref, ok := value[key].(string); ok {
					found(at, ref)
				}
				continue
			}
			walkRefs(value[key], at+"/"+key, found)
		}
	case []any:
		for i, one := range value {
			walkRefs(one, fmt.Sprintf("%s/%d", at, i), found)
		}
	}
}

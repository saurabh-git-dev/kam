package spec

import (
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"kam/internal/platform/product"
)

// Problem kinds that the document lists as codes, given by the caller.
type ProblemCodes []string

var pathParam = regexp.MustCompile(`[:*]([A-Za-z0-9_]+)`)

// Document is the OpenAPI 3.1 description of every declared route.
func (reg *Registry) Document(codes ProblemCodes) Schema {
	schemas := NewSchemas()
	schemas.rules = reg.fields
	for t, name := range reg.named {
		schemas.names[t] = name
		schemas.taken[name] = t
	}
	paths := Schema{}
	used := map[string]int{}
	tags := map[string]bool{}
	for _, route := range reg.Routes {
		operation := Schema{"operationId": operationID(route, used), "tags": []any{route.Tag}}
		tags[route.Tag] = true
		if route.Summary != "" {
			operation["summary"] = route.Summary
		}
		var parameters []any
		for _, param := range pathParam.FindAllStringSubmatch(route.Path, -1) {
			parameters = append(parameters, Schema{"name": param[1], "in": "path", "required": true, "schema": Schema{"type": "string"}})
		}
		if route.QueryType != nil {
			parameters = append(parameters, queryParameters(schemas, route.QueryType)...)
		}
		responses := Schema{"default": Schema{"$ref": "#/components/responses/Problem"}}
		route.schemas = map[int]Schema{}
		for status, answer := range route.Answers {
			responses[strconv.Itoa(status)] = answerSchema(schemas, status, answer)
			if answer.Type != nil {
				route.schemas[status] = answerBody(schemas, answer)
			}
		}
		if !route.Declared {
			responses["2XX"] = Schema{"description": "Not described yet."}
		}
		for _, status := range route.Problem {
			responses[strconv.Itoa(status)] = Schema{"$ref": "#/components/responses/Problem"}
		}
		if route.BodyType != nil {
			// base.Bind answers these for any body: one too large, and fields that break their limits.
			for _, status := range []string{"413", "422"} {
				responses[status] = Schema{"$ref": "#/components/responses/Problem"}
			}
		}
		if parameters != nil {
			operation["parameters"] = parameters
		}
		if route.BodyRaw != "" {
			operation["requestBody"] = Schema{"required": true, "content": Schema{route.BodyRaw: Schema{"schema": Schema{"contentMediaType": route.BodyRaw}}}}
		}
		if route.BodyType != nil {
			operation["requestBody"] = Schema{"required": true, "content": Schema{"application/json": Schema{"schema": schemas.Of(route.BodyType)}}}
		}
		if route.BodyRaw != "" || route.BodyType != nil {
			// The web app's generated client calls the body of every operation body, not by its type's name.
			operation["x-codegen-request-body-name"] = "body"
		}
		if route.public {
			operation["security"] = []any{}
		}
		operation["responses"] = responses
		path := pathParam.ReplaceAllString(route.Path, "{$1}")
		if paths[path] == nil {
			paths[path] = Schema{}
		}
		paths[path].(Schema)[strings.ToLower(route.Method)] = operation
	}
	var tagList []any
	for _, tag := range sortedKeys(tags) {
		tagList = append(tagList, Schema{"name": tag})
	}
	schemas.Components["Problem"] = problemSchema(codes)
	schemas.Components["FieldError"] = Schema{"type": "object", "required": []any{"detail", "pointer"}, "additionalProperties": false, "properties": Schema{
		"pointer": Schema{"type": "string", "description": "A JSON pointer into the request body, such as #/title."},
		"detail":  Schema{"type": "string"},
	}}
	components := Schema{}
	for name, schema := range schemas.Components {
		components[name] = schema
	}
	return Schema{
		"openapi":           "3.1.0",
		"jsonSchemaDialect": "https://json-schema.org/draft/2020-12/schema",
		"info": Schema{"title": product.Name + " API", "version": "1",
			"description": "Every error is an application/problem+json answer (RFC 9457), every list is {items, next}, " +
				"names are camelCase, times are RFC 3339 in UTC and dates are YYYY-MM-DD. Sign in with the session " +
				"cookie of the web app, or send an OAuth access token as a Bearer token."},
		"servers":  []any{Schema{"url": "/"}},
		"security": []any{Schema{"session": []any{}}, Schema{"oauth": []any{}}},
		"tags":     tagList,
		"paths":    paths,
		"components": Schema{
			"schemas": components,
			"responses": Schema{
				"Problem": Schema{"description": "A problem.", "headers": Schema{
					"X-Request-Id": Schema{"schema": Schema{"type": "string"}},
					"Retry-After":  Schema{"description": "On 429 and 503: seconds to wait.", "schema": Schema{"type": "integer"}},
				}, "content": Schema{"application/problem+json": Schema{"schema": Schema{"$ref": "#/components/schemas/Problem"}}}},
			},
			"securitySchemes": Schema{
				"session": Schema{"type": "apiKey", "in": "cookie", "name": product.Name + "_session"},
				"oauth":   Schema{"type": "http", "scheme": "bearer"},
			},
		},
	}
}

func answerSchema(schemas *Schemas, status int, answer Answer) Schema {
	description := http.StatusText(status)
	switch {
	case answer.Redirect:
		return Schema{"description": "Goes on at Location.", "headers": Schema{"Location": Schema{"schema": Schema{"type": "string"}}}}
	case answer.Stream:
		// OpenAPI 3.1 has no item schema yet: the schema describes each value of the stream, as 3.2's itemSchema does.
		return Schema{"description": description + ". A stream: each line or event is one value of this schema.", "content": Schema{answer.Raw: Schema{"schema": answerBody(schemas, answer)}}}
	case answer.Raw != "":
		return Schema{"description": description, "content": Schema{answer.Raw: Schema{}}}
	case answer.Type == nil:
		return Schema{"description": description}
	}
	out := Schema{"description": description, "content": Schema{"application/json": Schema{"schema": answerBody(schemas, answer)}}}
	if status == http.StatusCreated {
		out["headers"] = Schema{"Location": Schema{"description": "Where to read what was made.", "schema": Schema{"type": "string"}}}
	}
	return out
}

// answerBody is the schema of an answer, or anyOf its forms.
func answerBody(schemas *Schemas, answer Answer) Schema {
	if len(answer.Others) == 0 {
		return schemas.Of(answer.Type)
	}
	forms := []any{schemas.Of(answer.Type)}
	for _, other := range answer.Others {
		forms = append(forms, schemas.Of(other))
	}
	return Schema{"anyOf": forms}
}

func queryParameters(schemas *Schemas, t reflect.Type) []any {
	object := schemas.object(t)
	required := map[any]bool{}
	for _, name := range asList(object["required"]) {
		required[name] = true
	}
	var out []any
	properties := object["properties"].(Schema)
	for _, name := range sortedKeys(properties) {
		param := Schema{"name": name, "in": "query", "required": required[name], "schema": properties[name]}
		if schema, ok := properties[name].(Schema); ok && schema["type"] == "array" {
			param["explode"] = true
		}
		out = append(out, param)
	}
	return out
}

func problemSchema(codes ProblemCodes) Schema {
	var enum []any
	for _, code := range codes {
		enum = append(enum, code)
	}
	return Schema{"type": "object", "required": []any{"code", "instance", "requestId", "status", "title", "type"}, "properties": Schema{
		"type":      Schema{"type": "string", "format": "uri", "description": "A page on this " + product.Name + " that explains the problem."},
		"title":     Schema{"type": "string"},
		"status":    Schema{"type": "integer"},
		"detail":    Schema{"type": "string", "description": "What to tell the person, when " + product.Name + " knows more than the title."},
		"instance":  Schema{"type": "string"},
		"code":      Schema{"type": "string", "enum": enum},
		"requestId": Schema{"type": "string", "description": "Also in the X-Request-Id header and the server log."},
		"errors":    Schema{"type": "array", "items": Schema{"$ref": "#/components/schemas/FieldError"}},
		"error":     Schema{"type": "string", "deprecated": true, "description": "The detail, or the general sentence of the problem when there is none, for clients from before ATL-225."},
	}, "additionalProperties": true}
}

var methodName = regexp.MustCompile(`\.([A-Za-z0-9]+)(?:-fm|\.func[0-9.]+)*$`)

// operationID is the handler's name, such as board, made unique.
// reserved are words that JavaScript does not take as a name.
var reserved = map[string]bool{"break": true, "case": true, "catch": true, "class": true, "const": true, "continue": true,
	"debugger": true, "default": true, "delete": true, "do": true, "else": true, "export": true, "extends": true,
	"finally": true, "for": true, "function": true, "if": true, "import": true, "in": true, "instanceof": true,
	"new": true, "return": true, "super": true, "switch": true, "this": true, "throw": true, "try": true,
	"typeof": true, "var": true, "void": true, "while": true, "with": true, "yield": true, "let": true,
	"static": true, "enum": true, "await": true, "implements": true, "package": true, "protected": true,
	"interface": true, "private": true, "public": true, "null": true, "true": true, "false": true}

func operationID(route *Route, used map[string]int) string {
	name := "handler"
	if match := methodName.FindStringSubmatch(route.Handler); match != nil {
		name = match[1]
	}
	if route.Name != "" {
		name = route.Name
	}
	name = strings.ToLower(name[:1]) + name[1:]
	if reserved[name] {
		// delete and export can't name a function in the web app: say what they act on.
		name += strings.ToUpper(route.Tag[:1]) + strings.TrimSuffix(route.Tag[1:], "s")
	}
	used[name]++
	if used[name] > 1 {
		name += strconv.Itoa(used[name])
	}
	return name
}

func asList(value any) []any {
	list, _ := value.([]any)
	return list
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

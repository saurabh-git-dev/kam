package spec

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"kam/internal/core/base"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Schema is a JSON Schema (2020-12), as a map so that it is written as it is.
type Schema = map[string]any

// Schemas turns Go types into JSON Schemas, and names each struct once in components.
//
// Struct tags say more than Go can:
//   - json: the name; omitempty makes the field optional.
//   - enum:"a,b,c": the only values.
//   - format:"date", "date-time", "uuid", "email", "uri": the form of a string.
//   - nullable:"true": the field can be null, such as a slice that may be nil.
//   - doc:"...": what the field means.
//
// Pointers and pgtype values are nullable. A slice or map is not, unless it says so: an answer sends [] and {}.
type Schemas struct {
	Components map[string]Schema
	names      map[reflect.Type]string
	taken      map[string]reflect.Type
	// fields say more about fields of types that can't be tagged: see Registry.Present.
	rules map[reflect.Type]map[string]FieldRule
}

func NewSchemas() *Schemas {
	return &Schemas{Components: map[string]Schema{}, names: map[reflect.Type]string{}, taken: map[string]reflect.Type{}}
}

var (
	timeType     = reflect.TypeFor[time.Time]()
	uuidType     = reflect.TypeFor[uuid.UUID]()
	rawType      = reflect.TypeFor[json.RawMessage]()
	bytesType    = reflect.TypeFor[[]byte]()
	marshaler    = reflect.TypeFor[json.Marshaler]()
	textMarshal  = reflect.TypeOf((*interface{ MarshalText() ([]byte, error) })(nil)).Elem()
	pgtypeSchema = map[reflect.Type]Schema{
		reflect.TypeFor[pgtype.UUID]():        {"type": []any{"string", "null"}, "format": "uuid"},
		reflect.TypeFor[pgtype.Text]():        {"type": []any{"string", "null"}},
		reflect.TypeFor[pgtype.Timestamptz](): {"type": []any{"string", "null"}, "format": "date-time"},
		reflect.TypeFor[pgtype.Timestamp]():   {"type": []any{"string", "null"}, "format": "date-time"},
		reflect.TypeFor[pgtype.Date]():        {"type": []any{"string", "null"}, "format": "date"},
		reflect.TypeFor[pgtype.Int2]():        {"type": []any{"integer", "null"}},
		reflect.TypeFor[pgtype.Int4]():        {"type": []any{"integer", "null"}},
		reflect.TypeFor[pgtype.Int8]():        {"type": []any{"integer", "null"}},
		reflect.TypeFor[pgtype.Float8]():      {"type": []any{"number", "null"}},
		reflect.TypeFor[pgtype.Numeric]():     {"type": []any{"number", "null"}},
		reflect.TypeFor[pgtype.Bool]():        {"type": []any{"boolean", "null"}},
		// pgtype.Time has no JSON form of its own: Go writes its fields.
		reflect.TypeFor[pgtype.Time](): {"type": "object", "properties": Schema{"Microseconds": Schema{"type": "integer"}, "Valid": Schema{"type": "boolean"}},
			"required": []any{"Microseconds", "Valid"}, "additionalProperties": false},
	}
)

// Of is the schema of a Go type: a $ref for a named struct, or the schema itself.
func (s *Schemas) Of(t reflect.Type) Schema {
	if t == nil {
		return Schema{}
	}
	if t.Kind() == reflect.Pointer {
		return nullable(s.Of(t.Elem()))
	}
	if known, ok := pgtypeSchema[t]; ok {
		return copySchema(known)
	}
	switch t {
	case timeType:
		return Schema{"type": "string", "format": "date-time"}
	case uuidType:
		return Schema{"type": "string", "format": "uuid"}
	case rawType:
		return Schema{}
	case bytesType:
		return Schema{"type": "string", "contentEncoding": "base64"}
	}
	if shape, ok := t.MethodByName("Shape"); ok && t.Kind() != reflect.Interface && shape.Type.NumIn() == 1 && shape.Type.NumOut() == 1 {
		// base.Raw[T]: stored JSON in the shape of T.
		return s.Of(shape.Type.Out(0))
	}
	if t.Kind() != reflect.Interface && (t.Implements(marshaler) || reflect.PointerTo(t).Implements(marshaler)) {
		// Its own JSON form: anything, unless the type is known above.
		return Schema{}
	}
	if t.Kind() != reflect.Interface && t.Kind() != reflect.String && (t.Implements(textMarshal) || reflect.PointerTo(t).Implements(textMarshal)) {
		return Schema{"type": "string"}
	}
	switch t.Kind() {
	case reflect.Bool:
		return Schema{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return Schema{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return Schema{"type": "number"}
	case reflect.String:
		return Schema{"type": "string"}
	case reflect.Slice, reflect.Array:
		return Schema{"type": "array", "items": s.Of(t.Elem())}
	case reflect.Map:
		return Schema{"type": "object", "additionalProperties": s.Of(t.Elem())}
	case reflect.Interface:
		return Schema{}
	case reflect.Struct:
		if t.Name() == "" {
			return s.object(t)
		}
		name := s.name(t)
		if _, done := s.Components[name]; !done {
			s.Components[name] = Schema{} // stops recursion
			s.Components[name] = s.object(t)
		}
		return Schema{"$ref": "#/components/schemas/" + name}
	}
	panic(fmt.Sprintf("spec: no schema for %s", t))
}

// object is the schema of a struct's fields, with embedded structs flattened as encoding/json does.
func (s *Schemas) object(t reflect.Type) Schema {
	properties := Schema{}
	var required []any
	s.fields(t, properties, &required)
	object := Schema{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		sort.Slice(required, func(i, j int) bool { return required[i].(string) < required[j].(string) })
		object["required"] = required
	}
	return object
}

func (s *Schemas) fields(t reflect.Type, properties Schema, required *[]any) {
	// As in encoding/json, a struct's own fields win over those of a struct it embeds: own fields first.
	var embedded []reflect.StructField
	for field := range t.Fields() {
		field := field
		if field.Anonymous && strings.Split(field.Tag.Get("json"), ",")[0] == "" {
			embedded = append(embedded, field)
			continue
		}
		s.field(t, field, properties, required)
	}
	for _, field := range embedded {
		inner := field.Type
		if inner.Kind() == reflect.Pointer {
			inner = inner.Elem()
		}
		if inner.Kind() != reflect.Struct {
			s.field(t, field, properties, required)
			continue
		}
		more := Schema{}
		var moreRequired []any
		s.fields(inner, more, &moreRequired)
		for name, schema := range more {
			if _, own := properties[name]; !own {
				properties[name] = schema
			}
		}
		for _, name := range moreRequired {
			if !slices.Contains(*required, name) {
				*required = append(*required, name)
			}
		}
	}
}

func (s *Schemas) field(owner reflect.Type, field reflect.StructField, properties Schema, required *[]any) {
	tag := field.Tag.Get("json")
	if tag == "-" {
		return
	}
	name, options, _ := strings.Cut(tag, ",")
	if !field.IsExported() {
		return
	}
	if name == "" {
		name = field.Name
	}
	schema := s.Of(field.Type)
	if values := field.Tag.Get("enum"); values != "" {
		var list []any
		for _, value := range base.EnumValues(values) {
			list = append(list, value)
		}
		enum := Schema{"type": "string", "enum": list}
		if inner := field.Type; inner.Kind() == reflect.Slice || inner.Kind() == reflect.Array {
			schema = withNull(Schema{"type": "array", "items": enum}, isNullable(schema))
		} else {
			schema = withNull(enum, isNullable(schema))
		}
	}
	if format := field.Tag.Get("format"); format != "" {
		schema = merged(schema, Schema{"format": format})
	}
	if field.Tag.Get("nullable") == "true" {
		schema = nullable(schema)
	}
	if s.rules[owner][name].Present {
		schema = notNull(schema)
	}
	if doc := field.Tag.Get("doc"); doc != "" {
		schema = merged(schema, Schema{"description": doc})
	}
	if strings.Contains(options, "string") {
		schema = Schema{"type": "string"}
	}
	limits := base.ReadLimits(field.Tag.Get("check"))
	schema = limited(schema, field.Type, limits)
	properties[name] = schema
	if limits.Required || !strings.Contains(options, "omitempty") && !strings.Contains(options, "omitzero") {
		*required = append(*required, name)
	}
}

// limited adds the limits of a check tag, which Bind holds every body to, to the schema of its field.
func limited(schema Schema, t reflect.Type, limits base.Limits) Schema {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	low, high := "minimum", "maximum"
	switch t.Kind() {
	case reflect.String:
		low, high = "minLength", "maxLength"
		if limits.Required && limits.Min == nil {
			one := 1.0
			limits.Min = &one
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		low, high = "minItems", "maxItems"
		if t.Kind() == reflect.Map {
			low, high = "minProperties", "maxProperties"
		}
		if limits.Required && limits.Min == nil {
			one := 1.0
			limits.Min = &one
		}
	case reflect.Struct:
		return schema
	}
	extra := Schema{}
	if limits.Min != nil {
		extra[low] = *limits.Min
	}
	if limits.Max != nil {
		extra[high] = *limits.Max
	}
	if len(extra) == 0 {
		return schema
	}
	return merged(schema, extra)
}

var genericArgs = regexp.MustCompile(`\[(.*)\]$`)

// name is the component name of a struct: its Go name, made unique with its package when two share one.
// A generic type such as Page[Row] is PageOfRow.
func (s *Schemas) name(t reflect.Type) string {
	if name, ok := s.names[t]; ok {
		return name
	}
	name := t.Name()
	if match := genericArgs.FindStringSubmatch(name); match != nil {
		base := strings.TrimSuffix(name, match[0])
		var parts []string
		for arg := range strings.SplitSeq(match[1], ",") {
			arg = arg[strings.LastIndex(arg, ".")+1:]
			parts = append(parts, string(unicode.ToUpper(rune(arg[0])))+arg[1:])
		}
		name = base + "Of" + strings.Join(parts, "And")
	}
	name = string(unicode.ToUpper(rune(name[0]))) + name[1:]
	if other, ok := s.taken[name]; ok && other != t {
		pkg := t.PkgPath()[strings.LastIndex(t.PkgPath(), "/")+1:]
		name = string(unicode.ToUpper(rune(pkg[0]))) + pkg[1:] + name
	}
	s.taken[name] = t
	s.names[t] = name
	return name
}

func isNullable(schema Schema) bool {
	if types, ok := schema["type"].([]any); ok {
		for _, one := range types {
			if one == "null" {
				return true
			}
		}
	}
	if options, ok := schema["anyOf"].([]any); ok {
		for _, one := range options {
			if m, ok := one.(Schema); ok && m["type"] == "null" {
				return true
			}
		}
	}
	return false
}

func withNull(schema Schema, null bool) Schema {
	if null {
		return nullable(schema)
	}
	return schema
}

// notNull is a schema without null.
func notNull(schema Schema) Schema {
	if types, ok := schema["type"].([]any); ok {
		out := copySchema(schema)
		var kept []any
		for _, one := range types {
			if one != "null" {
				kept = append(kept, one)
			}
		}
		if len(kept) == 1 {
			out["type"] = kept[0]
		} else {
			out["type"] = kept
		}
		if enum, ok := out["enum"].([]any); ok {
			out["enum"] = slices.DeleteFunc(slices.Clone(enum), func(v any) bool { return v == nil })
		}
		return out
	}
	if options, ok := schema["anyOf"].([]any); ok {
		var kept []any
		for _, one := range options {
			if m, ok := one.(Schema); !ok || m["type"] != "null" {
				kept = append(kept, one)
			}
		}
		if len(kept) == 1 {
			return kept[0].(Schema)
		}
		return Schema{"anyOf": kept}
	}
	return schema
}

// nullable lets a schema also be null.
func nullable(schema Schema) Schema {
	if isNullable(schema) || len(schema) == 0 {
		return schema
	}
	if one, ok := schema["type"].(string); ok {
		out := copySchema(schema)
		out["type"] = []any{one, "null"}
		if enum, ok := out["enum"].([]any); ok {
			out["enum"] = append(append([]any{}, enum...), nil)
		}
		return out
	}
	return Schema{"anyOf": []any{schema, Schema{"type": "null"}}}
}

func merged(schema, more Schema) Schema {
	if ref, ok := schema["$ref"]; ok {
		// Siblings of $ref are allowed in 2020-12, but keep the reference whole.
		out := Schema{"$ref": ref}
		maps.Copy(out, more)
		return out
	}
	out := copySchema(schema)
	if options, ok := out["anyOf"].([]any); ok && more["format"] != nil {
		first := copySchema(options[0].(Schema))
		first["format"] = more["format"]
		out["anyOf"] = []any{first, options[1]}
		delete(more, "format")
	}
	maps.Copy(out, more)
	return out
}

func copySchema(schema Schema) Schema {
	out := Schema{}
	maps.Copy(out, schema)
	return out
}

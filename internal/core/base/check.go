package base

import (
	"fmt"
	"net/mail"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// A body says its own limits on its fields, and Bind holds every body to them, answering 422 with a JSON Pointer to
// each field that is wrong. The OpenAPI document gives the same limits (ATL-225):
//
//	Title  string    `json:"title" check:"required,max=250"`  // text: 1 to 250 characters
//	IDs    []string  `json:"ids" check:"min=1,max=100"`       // a list: 1 to 100 entries
//	Minutes int      `json:"minutes" check:"min=1,max=60"`    // a number: 1 to 60
//	Seen   *bool     `json:"seen" check:"required"`           // must be given
//	Kind   string    `json:"kind" enum:"a,b"`                 // one of these, or left out
//	Day    string    `json:"day" format:"date"`               // a date, or left out (also uuid, email, uri)
//
// "required" means not left out, not null and not empty: text with at least one character, an id other than the
// zero one. Text never holds a null character, which Postgres cannot store. Rules that join two fields, or that need
// the database, stay in the handler, which answers with Fields too.

// Limits are the rules of a check tag on a field of a body, such as check:"required,max=250". Bind holds every
// body to them and the OpenAPI document gives them.
type Limits struct {
	Required bool
	Min, Max *float64
}

// ReadLimits reads a check tag.
func ReadLimits(tag string) Limits {
	var limits Limits
	for rule := range strings.SplitSeq(tag, ",") {
		name, value, _ := strings.Cut(strings.TrimSpace(rule), "=")
		switch name {
		case "":
		case "required":
			limits.Required = true
		case "min", "max":
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				panic("check: " + rule + " needs a number")
			}
			if name == "min" {
				limits.Min = &number
			} else {
				limits.Max = &number
			}
		default:
			panic("check: unknown rule " + rule)
		}
	}
	return limits
}

// CheckBody gives what is wrong with each field of a bound body, by its tags.
func CheckBody(body any) []FieldError {
	var problems []FieldError
	checkValue(reflect.ValueOf(body), "#", &problems)
	return problems
}

func checkValue(v reflect.Value, at string, problems *[]FieldError) {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		for i := range t.NumField() {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			if field.Anonymous && name == "" {
				checkValue(v.Field(i), at, problems)
				continue
			}
			if name == "" {
				name = field.Name
			}
			checkField(v.Field(i), field, at+"/"+name, problems)
		}
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return
		}
		for i := range v.Len() {
			checkValue(v.Index(i), at+"/"+strconv.Itoa(i), problems)
		}
	case reflect.String:
		if strings.ContainsRune(v.String(), 0) {
			*problems = append(*problems, FieldError{Pointer: at, Detail: "This can't hold a null character."})
		}
	}
}

func checkField(v reflect.Value, field reflect.StructField, at string, problems *[]FieldError) {
	limits := ReadLimits(field.Tag.Get("check"))
	value := v
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			if limits.Required {
				*problems = append(*problems, FieldError{Pointer: at, Detail: "Give this."})
			}
			return
		}
		value = value.Elem()
	}
	if detail := checkLimits(value, limits, enumOf(field), field.Tag.Get("format")); detail != "" {
		*problems = append(*problems, FieldError{Pointer: at, Detail: detail})
		return
	}
	checkValue(value, at, problems)
}

func checkLimits(v reflect.Value, limits Limits, enum, format string) string {
	if v.Type() == reflect.TypeFor[uuid.UUID]() {
		if limits.Required && v.Interface() == uuid.Nil {
			return "Give this."
		}
		return ""
	}
	switch v.Kind() {
	case reflect.String:
		text := v.String()
		size := float64(utf8.RuneCountInString(text))
		if text == "" {
			if limits.Required || limits.Min != nil && *limits.Min > 0 {
				return "Give this."
			}
			return ""
		}
		if limits.Max != nil && size > *limits.Max {
			return fmt.Sprintf("Use at most %s characters.", number(*limits.Max))
		}
		if limits.Min != nil && size < *limits.Min {
			return fmt.Sprintf("Use at least %s characters.", number(*limits.Min))
		}
		if enum != "" && !slices.Contains(strings.Split(enum, ","), text) {
			return "Use one of: " + strings.ReplaceAll(enum, ",", ", ") + "."
		}
		if detail := checkFormat(text, format); detail != "" {
			return detail
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		size := float64(v.Len())
		if limits.Required && size == 0 {
			return "Give at least one."
		}
		if limits.Max != nil && size > *limits.Max {
			return fmt.Sprintf("Give at most %s.", number(*limits.Max))
		}
		if limits.Min != nil && size < *limits.Min {
			return fmt.Sprintf("Give at least %s.", number(*limits.Min))
		}
		if enum != "" && v.Kind() != reflect.Map {
			for i := range v.Len() {
				if one := v.Index(i); one.Kind() == reflect.String && !slices.Contains(strings.Split(enum, ","), one.String()) {
					return "Use only: " + strings.ReplaceAll(enum, ",", ", ") + "."
				}
			}
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8,
		reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		var value float64
		switch {
		case v.CanInt():
			value = float64(v.Int())
		case v.CanUint():
			value = float64(v.Uint())
		default:
			value = v.Float()
		}
		if limits.Min != nil && value < *limits.Min || limits.Max != nil && value > *limits.Max {
			switch {
			case limits.Min != nil && limits.Max != nil:
				return fmt.Sprintf("Use a number from %s to %s.", number(*limits.Min), number(*limits.Max))
			case limits.Min != nil:
				return fmt.Sprintf("Use a number of at least %s.", number(*limits.Min))
			default:
				return fmt.Sprintf("Use a number of at most %s.", number(*limits.Max))
			}
		}
	}
	return ""
}

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func checkFormat(text, format string) string {
	switch format {
	case "uuid":
		if uuid.Validate(text) != nil {
			return "This must be an id."
		}
	case "date":
		if _, err := time.Parse(time.DateOnly, text); err != nil || !datePattern.MatchString(text) {
			return "Use a date such as 2026-12-31."
		}
	case "date-time":
		if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
			return "Use a time such as 2026-12-31T09:00:00Z."
		}
	case "email":
		if address, err := mail.ParseAddress(text); err != nil || address.Address != text {
			return "Use an email address."
		}
	}
	return ""
}

func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

package board

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/core/board/queries"
	"github.com/google/uuid"
)

// Fields that a project adds to its work items. They are never required, because items also come from Slack and GitHub.

var (
	FieldKinds  = []string{"text", "number", "date", "choice", "choices", "person", "checkbox", "link"}
	fieldNumber = regexp.MustCompile(`^-?\d{1,15}(\.\d{1,6})?$`)
)

type FieldOption struct {
	ID   string `json:"id,omitempty" format:"uuid"`
	Name string `json:"name" check:"required,max=60"`
}

type boardField struct {
	queries.ProjectFieldsRow
	Options []queries.ProjectFieldOptionsRow `json:"options"`
}

// BoardFields gives the fields of a project and the value of every item, by item and field.
func (s Service) BoardFields(ctx context.Context, scope queries.ProjectFieldsParams) ([]boardField, map[uuid.UUID]map[uuid.UUID][]string, error) {
	rows, err := s.Queries.ProjectFields(ctx, scope)
	if err != nil || len(rows) == 0 {
		return []boardField{}, map[uuid.UUID]map[uuid.UUID][]string{}, err
	}
	options, err := s.Queries.ProjectFieldOptions(ctx, queries.ProjectFieldOptionsParams(scope))
	if err != nil {
		return nil, nil, err
	}
	saved, err := s.Queries.ProjectFieldValues(ctx, queries.ProjectFieldValuesParams(scope))
	if err != nil {
		return nil, nil, err
	}
	fields := make([]boardField, len(rows))
	for i, row := range rows {
		fields[i] = boardField{row, []queries.ProjectFieldOptionsRow{}}
		for _, one := range options {
			if one.FieldID == row.ID {
				fields[i].Options = append(fields[i].Options, one)
			}
		}
	}
	values := map[uuid.UUID]map[uuid.UUID][]string{}
	for _, one := range saved {
		if values[one.ItemID] == nil {
			values[one.ItemID] = map[uuid.UUID][]string{}
		}
		values[one.ItemID][one.FieldID] = one.Value
	}
	return fields, values, nil
}

// FieldValue checks what someone entered and gives it in the form that is stored. A reason means that it is refused.
func FieldValue(kind string, typed []string) (value []string, reason string) {
	value = []string{}
	for _, one := range typed {
		if one = strings.TrimSpace(one); one != "" && !slices.Contains(value, one) {
			value = append(value, one)
		}
	}
	if len(value) == 0 {
		return value, ""
	}
	if len(value) > 1 && kind != "choices" || len(value) > 100 {
		return nil, "This field holds one value."
	}
	first := value[0]
	switch kind {
	case "text":
		if utf8.RuneCountInString(first) > 2000 {
			return nil, "Use up to 2,000 characters."
		}
	case "number":
		if !fieldNumber.MatchString(first) {
			return nil, "Enter a number, such as 3 or 2.5."
		}
	case "date":
		if day, err := time.Parse(time.DateOnly, first); err != nil || day.Year() < 1900 || day.Year() > 2199 {
			return nil, "Enter a full date."
		}
	case "checkbox":
		if first != "yes" {
			return nil, "This field is on or off."
		}
	case "link":
		if u, err := url.Parse(first); err != nil || len(first) > 2000 || u.Scheme != "https" && u.Scheme != "http" || u.Hostname() == "" {
			return nil, "Enter a full address, such as https://example.com."
		}
	case "choices":
		slices.Sort(value)
	}
	return value, ""
}

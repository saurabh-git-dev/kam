package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// mostZones keeps one answer short.
const mostZones = 10

var worldTime = Tool{Name: "world_time", Description: "Show a moment in other time zones, with daylight saving applied: now, or a local time given in one zone. Use it instead of working out time differences yourself.",
	Properties: map[string]any{
		"at":   text("A local time in the from zone, as 2027-01-10T09:00, or 09:00 for today there. Leave out for now"),
		"from": text("The IANA time zone of at, such as Europe/Berlin. Leave out for the person's own"),
		"to":   texts("IANA time zones to show it in, such as America/New_York"),
	},
	Required: []string{"to"}, run: readWorldTime}

func readWorldTime(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		At   string   `json:"at"`
		From string   `json:"from"`
		To   []string `json:"to"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	now, err := t.today(ctx, who)
	if err != nil {
		return "", err
	}
	return worldTimes(now, input.At, input.From, input.To)
}

// worldTimes shows the moment at, local to from, in each zone of to. now carries the person's own zone.
func worldTimes(now time.Time, at, from string, to []string) (string, error) {
	if len(to) == 0 || len(to) > mostZones {
		return "", inputError(fmt.Sprintf("Give 1 to %d time zones in to.", mostZones))
	}
	start := now.Location()
	if from != "" {
		where, err := zone(from)
		if err != nil {
			return "", err
		}
		start = where
	}
	moment := now.In(start)
	switch at = strings.TrimSpace(at); {
	case at == "":
	case len(at) == len("15:04"):
		clock, err := time.Parse("15:04", at)
		if err != nil {
			return "", inputError("at must look like 09:00 or 2027-01-10T09:00.")
		}
		moment = time.Date(moment.Year(), moment.Month(), moment.Day(), clock.Hour(), clock.Minute(), 0, 0, start)
	default:
		local, err := time.ParseInLocation("2006-01-02T15:04", at, start)
		if err != nil {
			return "", inputError("at must look like 09:00 or 2027-01-10T09:00.")
		}
		moment = local
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s in %s\n", stamp(moment), start)
	for _, name := range to {
		where, err := zone(name)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "%s in %s\n", stamp(moment.In(where)), where)
	}
	return out.String(), nil
}

func zone(name string) (*time.Location, error) {
	where, err := time.LoadLocation(strings.TrimSpace(name))
	if err != nil || name == "" || strings.EqualFold(name, "Local") {
		return nil, inputError(fmt.Sprintf("%q is not an IANA time zone, such as Europe/Berlin.", name))
	}
	return where, nil
}

func stamp(at time.Time) string { return at.Format("Monday 2006-01-02 15:04 (UTC-07:00)") }

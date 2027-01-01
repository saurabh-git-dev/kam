package app

import (
	"testing"
	"time"

	"kam/internal/integrations/all"
)

func TestSchedule(t *testing.T) {
	want := map[string][2]time.Duration{
		"inbox and notifications": {5 * time.Second, 5 * time.Second},
		"notification cleanup":    {time.Minute, time.Minute},
		"web push":                {3 * time.Second, 3 * time.Second},
		"webhooks":                {2 * time.Second, 2 * time.Second},
		"webhook cleanup":         {time.Hour, time.Hour},
		"attachment work":         {0, 5 * time.Second},
		"posts to discussions":    {0, 5 * time.Second},
		"discussion import":       {0, 10 * time.Second},
		"discussion files":        {3 * time.Second, 5 * time.Second},
		"discussion upkeep":       {time.Minute, time.Hour},
		"chat cleanup":            {0, time.Hour},
		"reminders":               {0, 5 * time.Minute},
		"personal reminders":      {0, time.Minute},
		"stopped pilot answers":   {30 * time.Second, time.Minute},
		"backups":                 {0, 30 * time.Second},
		"code-host hooks":         {30 * time.Second, time.Hour},
	}
	if len(Schedule) != len(want) {
		t.Errorf("%d entries, want %d", len(Schedule), len(want))
	}
	for _, entry := range Schedule {
		if got, ok := want[entry.Name]; !ok || got != [2]time.Duration{entry.First, entry.Every} || entry.Round == nil {
			t.Errorf("%s: first %s, every %s; want %v", entry.Name, entry.First, entry.Every, got)
		}
	}
}

func TestPlugged(t *testing.T) {
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	want := map[string][2]time.Duration{
		"github installations": {30 * time.Second, time.Hour},
		"slack files":          {0, 5 * time.Second},
		"slack account owners": {20 * time.Second, time.Hour},
	}
	plugged := Plugged()
	if len(plugged) != len(want) {
		t.Errorf("%d entries, want %d", len(plugged), len(want))
	}
	for _, entry := range plugged {
		if got, ok := want[entry.Name]; !ok || got != [2]time.Duration{entry.First, entry.Every} || entry.Round == nil {
			t.Errorf("%s: first %s, every %s; want %v", entry.Name, entry.First, entry.Every, got)
		}
	}
}

package main

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/jiyeol-lee/cli/internal/gcal"
	"google.golang.org/api/calendar/v3"
)

type calendarEvents []*calendar.Event

func (events calendarEvents) ListEvents(context.Context, string, time.Time, time.Time, string) ([]*calendar.Event, string, error) {
	return events, "", nil
}

func TestCalendarCommands(t *testing.T) {
	events := calendarEvents{
		{
			Summary: "Standup",
			Start:   &calendar.EventDateTime{DateTime: "2026-01-05T09:00:00Z"},
			End:     &calendar.EventDateTime{DateTime: "2026-01-05T09:30:00Z"},
		},
		{
			Summary: "Review",
			Start:   &calendar.EventDateTime{DateTime: "2026-01-05T10:00:00Z"},
			End:     &calendar.EventDateTime{DateTime: "2026-01-05T11:00:00Z"},
		},
	}
	newCalendar := func(context.Context) (gcal.Calendar, error) {
		return gcal.Calendar{
			Source:   events,
			Location: time.UTC,
			Now:      func() time.Time { return time.Date(2026, 1, 5, 9, 15, 0, 0, time.UTC) },
		}, nil
	}
	for _, tt := range []struct {
		command string
		want    string
	}{
		{"list", "Standup (09:00 - 09:30), Review (10:00 - 11:00)\n"},
		{"soon", "Review (10:00 - 11:00)\n"},
		{"in-progress", "Standup (09:00 - 09:30)\n"},
	} {
		t.Run(tt.command, func(t *testing.T) {
			var out bytes.Buffer
			args := []string{"gcal", tt.command, "--text", "--join", ", "}
			if err := run(t.Context(), args, &out, newCalendar); err != nil {
				t.Fatal(err)
			}
			if out.String() != tt.want {
				t.Fatalf("stdout = %q, want %q", out.String(), tt.want)
			}
		})
	}
}

func TestHelpAndInvalidCommandsSkipCalendarSetup(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	for _, tt := range []struct {
		name string
		args []string
		help bool
	}{
		{name: "missing app"},
		{name: "unknown app", args: []string{"typo"}},
		{name: "missing command", args: []string{"gcal"}},
		{name: "unknown command", args: []string{"gcal", "remove"}},
		{name: "invalid option", args: []string{"gcal", "list", "--json"}},
		{name: "extra argument", args: []string{"gcal", "soon", "--text", "extra"}},
		{name: "help", args: []string{"gcal", "--help"}, help: true},
		{name: "command help", args: []string{"gcal", "list", "--help"}, help: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(t.Context(), tt.args, &out, func(context.Context) (gcal.Calendar, error) {
				t.Fatal("unexpected calendar setup")
				return gcal.Calendar{}, nil
			})
			if tt.help {
				if err != nil || out.String() != gcal.Usage+"\n" {
					t.Fatalf("stdout = %q, error = %v", out.String(), err)
				}
			} else if err == nil || out.Len() != 0 {
				t.Fatalf("expected a usage error and no stdout, got %v and %q", err, out.String())
			}
		})
	}
}

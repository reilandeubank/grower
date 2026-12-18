package schedule

import (
	"slices"
	"testing"
)

func dates(ds []Date) []string {
	out := make([]string, len(ds))
	for i, v := range ds {
		out[i] = v.String()
	}
	return out
}

func TestPlanned(t *testing.T) {
	weekly := Task{IntervalDays: 7, Anchor: FromCompletion, StartOn: d("2026-05-01")}
	fixed := Task{IntervalDays: 7, Anchor: Fixed, StartOn: d("2026-05-01")}
	seasonal := Task{IntervalDays: 10, Anchor: FromCompletion, StartOn: d("2026-01-01"), Kind: "water", Seasonal: true}
	tests := []struct {
		name     string
		task     Task
		events   []Event
		from, to string
		want     []string
	}{
		{"due on time through the range", weekly, []Event{done("2026-05-01")}, "2026-05-05", "2026-05-22", []string{"2026-05-08", "2026-05-15", "2026-05-22"}},
		{"overdue at the start gets nothing", weekly, []Event{done("2026-04-20")}, "2026-05-05", "2026-05-20", nil},
		{"never done, started before the range, gets nothing", weekly, nil, "2026-05-05", "2026-05-12", nil},
		{"never done, starts in the range", Task{IntervalDays: 7, StartOn: d("2026-05-06")}, nil, "2026-05-05", "2026-05-13", []string{"2026-05-06", "2026-05-13"}},
		{"starts after the range", Task{IntervalDays: 3, StartOn: d("2026-06-01")}, nil, "2026-05-05", "2026-05-20", nil},
		{"not due in the range", Task{IntervalDays: 30, StartOn: d("2026-05-01")}, []Event{done("2026-05-01")}, "2026-05-05", "2026-05-20", nil},
		{"one-day range", weekly, []Event{done("2026-05-01")}, "2026-05-08", "2026-05-08", []string{"2026-05-08"}},
		{"empty range", weekly, []Event{done("2026-05-01")}, "2026-05-08", "2026-05-07", nil},
		{"fixed keeps its calendar", fixed, []Event{done("2026-05-01")}, "2026-05-05", "2026-05-22", []string{"2026-05-08", "2026-05-15", "2026-05-22"}},
		{"snooze into the range", weekly, []Event{done("2026-05-01"), snoozed("2026-05-07", "2026-05-10")}, "2026-05-05", "2026-05-20", []string{"2026-05-10", "2026-05-17"}},
		{"done during the range already counts", weekly, []Event{done("2026-05-01"), done("2026-05-09")}, "2026-05-05", "2026-05-20", []string{"2026-05-16"}},
		{"daily", Task{IntervalDays: 1, StartOn: d("2026-05-01")}, []Event{done("2026-05-04")}, "2026-05-05", "2026-05-07", []string{"2026-05-05", "2026-05-06", "2026-05-07"}},
		// July is 85 % for water in the north: round(10 × 0.85) = 9 (8.5 rounds up).
		{"seasonal interval follows each planned day's month", seasonal, []Event{done("2026-06-25")}, "2026-07-01", "2026-07-31", []string{"2026-07-04", "2026-07-13", "2026-07-22", "2026-07-31"}},
		{"soil check plans from its learned interval", soilCheck(), []Event{watered("2026-05-01", 2)}, "2026-05-05", "2026-05-20", []string{"2026-05-08", "2026-05-15"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dates(Planned(tt.task, tt.events, North, d(tt.from), d(tt.to)))
			if !slices.Equal(got, tt.want) && (len(got) != 0 || len(tt.want) != 0) {
				t.Errorf("Planned = %v, want %v", got, tt.want)
			}
		})
	}
}

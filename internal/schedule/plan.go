package schedule

import "slices"

// Planned returns the days a task falls due from `from` through `to`, assuming each is
// done on the day it falls due (docs/architecture.md, "Vacation mode"). A task already
// overdue on `from` stays overdue, so it gets nothing. A soil-check task's checks count
// as waterings, since the plan can't know the readings.
func Planned(t Task, events []Event, h Hemisphere, from, to Date) []Date {
	evs := slices.Clone(events)
	var out []Date
	// Every planned done moves the next due date at least a day on, so the loop ends;
	// the bound is a backstop.
	for range to.Sub(from) + 1 {
		due := NextDue(t, evs, h)
		if due.Before(from) || due.After(to) {
			break
		}
		out = append(out, due)
		evs = append(evs, Event{Kind: Done, On: due})
	}
	return out
}

package schedule

import "slices"

const (
	// maxCheckDays caps how far ahead a check is scheduled, so a slow estimate or an odd
	// reading never leaves the soil unchecked for long.
	maxCheckDays = 14
	// recentCycles is how many of the latest observed cycles the drying time follows.
	recentCycles = 3
	// wet is the top of the meter's scale.
	wet = 10
)

// DryingDays is how many days the soil takes to dry out after watering, learned from the
// event log (docs/architecture.md): the median of the last three observed cycles, with
// IntervalDays standing in for each one not yet observed, so one odd cycle can't set the
// schedule on its own. ok is false for a task without soil checks, or until a cycle has
// been observed. events are the task's non-voided events in insertion order.
func DryingDays(t Task, events []Event) (days int, ok bool) {
	if !t.MoistureCheck {
		return 0, false
	}
	return dryingDays(t, sortEvents(t, events))
}

func dryingDays(t Task, sorted []Event) (int, bool) {
	observed := observedCycles(t, sorted)
	if len(observed) == 0 {
		return 0, false
	}
	recent := slices.Clone(observed[max(0, len(observed)-recentCycles):])
	for len(recent) < recentCycles {
		recent = append(recent, t.IntervalDays) // the first estimate, until observed
	}
	slices.Sort(recent)
	return recent[recentCycles/2], true
}

// HasRecentCycles reports whether events, the latest part of a task's log, hold every cycle
// DryingDays follows: then the task's schedule is the same as from its whole log, as long as
// the part also has its latest done, skip and reading. Today loads that part and checks.
func HasRecentCycles(t Task, events []Event) bool {
	return len(observedCycles(t, sortEvents(t, events))) >= recentCycles
}

// observedCycles lists the drying times seen so far, oldest first: a watering whose cycle
// ended (cycleEnd) on a later day.
func observedCycles(t Task, sorted []Event) []int {
	var observed []int
	for i, e := range sorted {
		if e.Kind != Done {
			continue
		}
		if on, ok := cycleEnd(t, sorted[i+1:]); ok {
			if d := on.Sub(e.On); d >= 1 {
				observed = append(observed, d)
			}
		}
	}
	return observed
}

// cycleEnd is when the soil was seen to be dry after a watering, given the events that
// follow it: the first dry check, else the next watering, whose own reading (taken just
// before) or, without one, the watering itself says it was time. ok is false while the
// cycle is still open.
func cycleEnd(t Task, after []Event) (Date, bool) {
	for _, e := range after {
		if e.Kind == Done || (e.Kind == Checked && e.Reading <= t.WaterAt) {
			return e.On, true
		}
	}
	return Date{}, false
}

// learned is the drying time if one has been observed, else the task's interval: the
// first estimate.
func learned(t Task, sorted []Event) int {
	if d, ok := dryingDays(t, sorted); ok {
		return d
	}
	return t.IntervalDays
}

// nextCheck is a moisture-check task's next check before any snooze (docs/architecture.md). It
// counts from the latest done, skip or check, whatever the anchor or season.
func nextCheck(t Task, sorted []Event) Date {
	i := len(sorted) - 1
	for i >= 0 && sorted[i].Kind == Snoozed {
		i--
	}
	if i < 0 {
		return t.StartOn
	}
	last := sorted[i]
	if last.Kind != Checked {
		return last.On.AddDays(learned(t, sorted))
	}
	c, r := last.On, last.Reading
	if r <= t.WaterAt {
		return c.AddDays(1) // dry but not watered yet: ask again tomorrow
	}
	w, watered := lastWatering(sorted[:i])
	var remaining int
	switch {
	case watered && c.After(w) && r < wet:
		// The soil lost wet − r points in c − w days. At that rate it reaches WaterAt in
		// (r − WaterAt) × (c − w) / (wet − r) days, rounded up so the check isn't early.
		n, per := (r-t.WaterAt)*c.Sub(w), wet-r
		remaining = (n + per - 1) / per
	case watered:
		remaining = learned(t, sorted) - c.Sub(w)
	default:
		remaining = 2
	}
	return c.AddDays(min(max(remaining, 1), maxCheckDays))
}

// lastWatering is the date of the latest done in sorted.
func lastWatering(sorted []Event) (Date, bool) {
	for i := len(sorted) - 1; i >= 0; i-- {
		if sorted[i].Kind == Done {
			return sorted[i].On, true
		}
	}
	return Date{}, false
}

// LastReading is the latest event that carries a meter reading: by date, then by
// insertion order within a day.
func LastReading(events []Event) (Event, bool) {
	var last Event
	found := false
	for _, e := range events {
		if e.Reading > 0 && (!found || !e.On.Before(last.On)) {
			last, found = e, true
		}
	}
	return last, found
}

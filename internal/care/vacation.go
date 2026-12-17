package care

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/reilandeubank/grower/internal/db"
	"github.com/reilandeubank/grower/internal/db/dbgen"
	"github.com/reilandeubank/grower/internal/schedule"
)

// MaxVacationDays bounds a trip, so a typo in the year can't plan care for a decade.
const MaxVacationDays = 90

// VacationNote is the note on care logged after a vacation, so history shows where it came from.
const VacationNote = "Logged after vacation"

// Vacation is the household's trip (docs/architecture.md, "Vacation mode"): one at a
// time, from Start through End.
type Vacation struct {
	Start, End schedule.Date
}

// VacationStatus is where a trip stands on a given day. Values match the API.
type VacationStatus string

const (
	Upcoming VacationStatus = "upcoming"
	Away     VacationStatus = "away"
	// Back means the trip has ended but nobody has said how the plants were looked after.
	Back VacationStatus = "back"
)

// Status is where v stands on today.
func (v Vacation) Status(today schedule.Date) VacationStatus {
	switch {
	case today.Before(v.Start):
		return Upcoming
	case today.After(v.End):
		return Back
	default:
		return Away
	}
}

// Covers reports whether on is a day of the trip.
func (v Vacation) Covers(on schedule.Date) bool { return v.Status(on) == Away }

// LoadVacation returns the household's trip; ok is false when none is set.
func LoadVacation(ctx context.Context, q *dbgen.Queries) (v Vacation, ok bool, err error) {
	row, err := q.GetVacation(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Vacation{}, false, nil
	}
	if err != nil {
		return Vacation{}, false, fmt.Errorf("load vacation: %w", err)
	}
	if v.Start, err = schedule.Parse(row.StartsOn); err != nil {
		return Vacation{}, false, err
	}
	if v.End, err = schedule.Parse(row.EndsOn); err != nil {
		return Vacation{}, false, err
	}
	return v, true, nil
}

// ReturnChoice is how the plants were looked after while away. Values match the API.
type ReturnChoice string

const (
	// OnSchedule: everything was done on the days it fell due.
	OnSchedule ReturnChoice = "on_schedule"
	// WateredOn: every plant was watered on one day.
	WateredOn ReturnChoice = "watered_on"
	// Nothing: nothing to log.
	Nothing ReturnChoice = "nothing"
)

var (
	// ErrNoVacation means no trip is set.
	ErrNoVacation = errors.New("no vacation")
	// ErrNotStarted means the trip hasn't begun, so there is nothing to log yet.
	ErrNotStarted = errors.New("vacation has not started")
)

// Return logs the care a trip had, as choice describes, and ends the trip. It runs in
// q's transaction and returns how many events it logged. wateredOn is used only for
// WateredOn. The caller validates choice and wateredOn.
func Return(ctx context.Context, q *dbgen.Queries, cal Calendar, choice ReturnChoice, wateredOn schedule.Date, now time.Time) (int, error) {
	v, ok, err := LoadVacation(ctx, q)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, ErrNoVacation
	}
	if v.Status(cal.Today) == Upcoming {
		return 0, ErrNotStarted
	}
	logged := 0
	if choice != Nothing {
		if logged, err = logReturn(ctx, q, cal, v, choice, wateredOn, now); err != nil {
			return 0, err
		}
	}
	if _, err := q.DeleteVacation(ctx); err != nil {
		return 0, fmt.Errorf("end vacation: %w", err)
	}
	return logged, nil
}

// logReturn writes the done events for OnSchedule or WateredOn.
func logReturn(ctx context.Context, q *dbgen.Queries, cal Calendar, v Vacation, choice ReturnChoice, wateredOn schedule.Date, now time.Time) (int, error) {
	rows, err := q.ListActiveTasks(ctx)
	if err != nil {
		return 0, fmt.Errorf("list active tasks: %w", err)
	}
	events, err := loadEvents(ctx, q, rows)
	if err != nil {
		return 0, err
	}
	// Up to yesterday: what is due today is still today's to do.
	last := v.End
	if yesterday := cal.Today.AddDays(-1); yesterday.Before(last) {
		last = yesterday
	}
	stamp := db.FormatTime(now)
	logged := 0
	for _, r := range rows {
		task, evs, err := scheduleInput(r.CareTask, events[r.CareTask.ID])
		if err != nil {
			return 0, err
		}
		var days []schedule.Date
		switch {
		case choice == OnSchedule && r.CareTask.Kind != "check_in":
			// A check-in is the household's own note on the plant; nobody wrote one.
			days = schedule.Planned(task, evs, cal.Hemisphere, v.Start, last)
		case choice == WateredOn && r.CareTask.Kind == "water" && !schedule.CompletedSince(evs, wateredOn):
			days = []schedule.Date{wateredOn}
		}
		for _, on := range days {
			if _, err := q.CreateEvent(ctx, dbgen.CreateEventParams{
				ID: db.NewID(), TaskID: r.CareTask.ID, Kind: string(schedule.Done), LocalDate: on.String(),
				Note: VacationNote, OccurredAt: stamp, CreatedAt: stamp,
			}); err != nil {
				return 0, fmt.Errorf("log care for task %s: %w", r.CareTask.ID, err)
			}
			logged++
		}
	}
	return logged, nil
}

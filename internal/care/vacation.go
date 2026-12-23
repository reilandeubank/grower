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

// VacationNote is the note on care logged after a vacation, so history shows where it came from.
const VacationNote = "Logged after vacation"

// Vacation is the household's trip (docs/architecture.md, "Vacation mode"): one at a
// time, from Start through End.
type Vacation struct {
	Start, End schedule.Date
}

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
	// Nothing: nothing to log, which also cancels a trip.
	Nothing ReturnChoice = "nothing"
)

// ErrNoVacation means no trip is set.
var ErrNoVacation = errors.New("no vacation")

// Return logs the care a trip had, as choice describes, and ends the trip. It runs in
// q's transaction. wateredOn is used only for WateredOn. The caller validates choice
// and wateredOn.
func Return(ctx context.Context, q *dbgen.Queries, cal Calendar, choice ReturnChoice, wateredOn schedule.Date, now time.Time) error {
	v, ok, err := LoadVacation(ctx, q)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoVacation
	}
	if choice != Nothing {
		if err := logReturn(ctx, q, cal, v, choice, wateredOn, now); err != nil {
			return err
		}
	}
	if _, err := q.DeleteVacation(ctx); err != nil {
		return fmt.Errorf("end vacation: %w", err)
	}
	return nil
}

// logReturn writes the done events for OnSchedule or WateredOn.
func logReturn(ctx context.Context, q *dbgen.Queries, cal Calendar, v Vacation, choice ReturnChoice, wateredOn schedule.Date, now time.Time) error {
	rows, err := q.ListActiveTasks(ctx)
	if err != nil {
		return fmt.Errorf("list active tasks: %w", err)
	}
	events, err := loadEvents(ctx, q, rows)
	if err != nil {
		return err
	}
	// Up to yesterday: what is due today is still today's to do.
	last := v.End
	if yesterday := cal.Today.AddDays(-1); yesterday.Before(last) {
		last = yesterday
	}
	stamp := db.FormatTime(now)
	for _, r := range rows {
		task, evs, err := scheduleInput(r.CareTask, events[r.CareTask.ID])
		if err != nil {
			return err
		}
		var days []schedule.Date
		switch {
		case choice == OnSchedule && r.CareTask.Kind != "check_in":
			// A check-in is the household's own note on the plant; nobody wrote one.
			days = schedule.Planned(task, evs, cal.Hemisphere, v.Start, last)
		case choice == WateredOn && r.CareTask.Kind == "water" && !task.StartOn.After(wateredOn):
			days = []schedule.Date{wateredOn}
		}
		for _, on := range days {
			if _, err := q.CreateEvent(ctx, dbgen.CreateEventParams{
				ID: db.NewID(), TaskID: r.CareTask.ID, Kind: string(schedule.Done), LocalDate: on.String(),
				Note: VacationNote, OccurredAt: stamp, CreatedAt: stamp,
			}); err != nil {
				return fmt.Errorf("log care for task %s: %w", r.CareTask.ID, err)
			}
		}
	}
	return nil
}

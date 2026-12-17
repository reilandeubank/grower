package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/reilandeubank/grower/internal/apigen"
	"github.com/reilandeubank/grower/internal/care"
	"github.com/reilandeubank/grower/internal/db"
	"github.com/reilandeubank/grower/internal/db/dbgen"
	"github.com/reilandeubank/grower/internal/schedule"
)

// wateredOnBefore is how many days before a trip "watered on" may be: the day before
// leaving, or a little earlier.
const wateredOnBefore = 30

// GetVacation returns the household's trip, with its status for the user's today.
func (h *Handler) GetVacation(ctx context.Context, _ apigen.GetVacationRequestObject) (apigen.GetVacationResponseObject, error) {
	cal, err := h.calendar(ctx)
	if err != nil {
		return nil, err
	}
	v, ok, err := care.LoadVacation(ctx, h.db.Reader())
	if err != nil {
		return nil, err
	}
	res := apigen.VacationState{}
	if ok {
		out := vacationOf(v, cal.Today)
		res.Vacation = &out
	}
	return apigen.GetVacation200JSONResponse(res), nil
}

// SetVacation sets the household's trip, replacing any other.
func (h *Handler) SetVacation(ctx context.Context, req apigen.SetVacationRequestObject) (apigen.SetVacationResponseObject, error) {
	cal, err := h.calendar(ctx)
	if err != nil {
		return nil, err
	}
	v := care.Vacation{Start: schedule.DateOf(req.Body.StartsOn.Time), End: schedule.DateOf(req.Body.EndsOn.Time)}
	bad := func(detail string) (apigen.SetVacationResponseObject, error) {
		return apigen.SetVacation400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: badRequest(detail)}, nil
	}
	switch days := v.End.Sub(v.Start); {
	case days < 0:
		return bad("The last day can't be before the first.")
	case days >= care.MaxVacationDays:
		return bad(fmt.Sprintf("A trip can be at most %d days.", care.MaxVacationDays))
	case v.Start.Sub(cal.Today) > 365, cal.Today.Sub(v.End) > care.MaxVacationDays:
		return bad("Pick dates within a year of today.")
	}
	row, err := h.db.Writer().SetVacation(ctx, dbgen.SetVacationParams{StartsOn: v.Start.String(), EndsOn: v.End.String(), Now: db.FormatTime(h.auth.Now())})
	if err != nil {
		return nil, fmt.Errorf("set vacation: %w", err)
	}
	if v.Start, err = schedule.Parse(row.StartsOn); err != nil {
		return nil, err
	}
	if v.End, err = schedule.Parse(row.EndsOn); err != nil {
		return nil, err
	}
	return apigen.SetVacation200JSONResponse(vacationOf(v, cal.Today)), nil
}

// DeleteVacation cancels the trip, logging nothing.
func (h *Handler) DeleteVacation(ctx context.Context, _ apigen.DeleteVacationRequestObject) (apigen.DeleteVacationResponseObject, error) {
	if _, err := h.db.Writer().DeleteVacation(ctx); err != nil {
		return nil, fmt.Errorf("delete vacation: %w", err)
	}
	return apigen.DeleteVacation204Response{}, nil
}

// ReturnFromVacation logs the care the plants had while away, then ends the trip.
func (h *Handler) ReturnFromVacation(ctx context.Context, req apigen.ReturnFromVacationRequestObject) (apigen.ReturnFromVacationResponseObject, error) {
	cal, err := h.calendar(ctx)
	if err != nil {
		return nil, err
	}
	bad := func(detail string) (apigen.ReturnFromVacationResponseObject, error) {
		return apigen.ReturnFromVacation400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: badRequest(detail)}, nil
	}
	choice := req.Body.Choice
	if !choice.Valid() {
		return bad("Choice must be on_schedule, watered_on or nothing.")
	}
	var on schedule.Date
	switch {
	case choice == apigen.WateredOn && req.Body.Date == nil:
		return bad("Pick the day everything was watered.")
	case choice != apigen.WateredOn && req.Body.Date != nil:
		return bad("A date goes only with watered_on.")
	case req.Body.Date != nil:
		on = schedule.DateOf(req.Body.Date.Time)
		if on.After(cal.Today) {
			return bad("That day hasn't happened yet.")
		}
	}

	var logged int
	err = h.db.InTx(ctx, func(q *dbgen.Queries) error {
		if choice == apigen.WateredOn {
			// Checked here, in the transaction, against the trip being ended.
			v, ok, err := care.LoadVacation(ctx, q)
			if err != nil {
				return err
			}
			if ok && v.Start.Sub(on) > wateredOnBefore {
				return errTooEarly
			}
		}
		logged, err = care.Return(ctx, q, cal, care.ReturnChoice(choice), on, h.auth.Now())
		return err
	})
	switch {
	case errors.Is(err, errTooEarly):
		return bad(fmt.Sprintf("Pick a day no more than %d days before the trip.", wateredOnBefore))
	case errors.Is(err, care.ErrNoVacation):
		return apigen.ReturnFromVacation404ApplicationProblemPlusJSONResponse(problem(http.StatusNotFound, "No vacation is set.")), nil
	case errors.Is(err, care.ErrNotStarted):
		return apigen.ReturnFromVacation409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, "The trip hasn't started yet. Change or cancel it instead.")), nil
	case err != nil:
		return nil, fmt.Errorf("return from vacation: %w", err)
	}
	return apigen.ReturnFromVacation200JSONResponse{Logged: logged}, nil
}

var errTooEarly = errors.New("watered too long before the trip")

func vacationOf(v care.Vacation, today schedule.Date) apigen.Vacation {
	return apigen.Vacation{StartsOn: apiDate(v.Start), EndsOn: apiDate(v.End), Status: apigen.VacationStatus(v.Status(today))}
}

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

// GetVacation returns the household's trip, if one is set.
func (h *Handler) GetVacation(ctx context.Context, _ apigen.GetVacationRequestObject) (apigen.GetVacationResponseObject, error) {
	v, ok, err := care.LoadVacation(ctx, h.db.Reader())
	if err != nil {
		return nil, err
	}
	res := apigen.VacationState{}
	if ok {
		res.Vacation = &apigen.Vacation{StartsOn: apiDate(v.Start), EndsOn: apiDate(v.End)}
	}
	return apigen.GetVacation200JSONResponse(res), nil
}

// SetVacation sets the household's trip, replacing any other.
func (h *Handler) SetVacation(ctx context.Context, req apigen.SetVacationRequestObject) (apigen.SetVacationResponseObject, error) {
	start, end := schedule.DateOf(req.Body.StartsOn.Time), schedule.DateOf(req.Body.EndsOn.Time)
	if end.Before(start) {
		return apigen.SetVacation400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: badRequest("The last day can't be before the first.")}, nil
	}
	if _, err := h.db.Writer().SetVacation(ctx, dbgen.SetVacationParams{StartsOn: start.String(), EndsOn: end.String(), Now: db.FormatTime(h.auth.Now())}); err != nil {
		return nil, fmt.Errorf("set vacation: %w", err)
	}
	return apigen.SetVacation200JSONResponse{StartsOn: apiDate(start), EndsOn: apiDate(end)}, nil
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
	if choice == apigen.WateredOn {
		if req.Body.Date == nil {
			return bad("Pick the day everything was watered.")
		}
		if on = schedule.DateOf(req.Body.Date.Time); on.After(cal.Today) {
			return bad("That day hasn't happened yet.")
		}
	}
	err = h.db.InTx(ctx, func(q *dbgen.Queries) error {
		return care.Return(ctx, q, cal, care.ReturnChoice(choice), on, h.auth.Now())
	})
	switch {
	case errors.Is(err, care.ErrNoVacation):
		return apigen.ReturnFromVacation404ApplicationProblemPlusJSONResponse(problem(http.StatusNotFound, "No vacation is set.")), nil
	case err != nil:
		return nil, fmt.Errorf("return from vacation: %w", err)
	}
	return apigen.ReturnFromVacation204Response{}, nil
}

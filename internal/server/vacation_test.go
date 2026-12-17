package server

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/reilandeubank/grower/internal/apigen"
)

func (e *env) vacation(c *http.Cookie) *apigen.Vacation {
	e.t.Helper()
	return expectJSON[apigen.VacationState](e.t, e.call(c, http.MethodGet, "/api/v1/vacation", ""), http.StatusOK).Vacation
}

func (e *env) setVacation(c *http.Cookie, start, end string) apigen.Vacation {
	e.t.Helper()
	return expectJSON[apigen.Vacation](e.t, e.call(c, http.MethodPut, "/api/v1/vacation", `{"starts_on":"`+start+`","ends_on":"`+end+`"}`), http.StatusOK)
}

// history lists a plant's care as "kind@date" with the note, oldest first.
func (e *env) history(c *http.Cookie, plantID string) string {
	e.t.Helper()
	list := expectJSON[apigen.CareEventList](e.t, e.call(c, http.MethodGet, "/api/v1/plants/"+plantID+"/events", ""), http.StatusOK)
	var out []string
	for _, h := range list.Items {
		out = append(out, string(h.TaskKind)+"/"+string(h.Event.Kind)+"@"+h.Event.LocalDate.String()+":"+h.Event.Note)
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

func TestVacationTrip(t *testing.T) {
	e := newEnv(t, envOptions{}) // today is 2026-05-01 in Chicago
	c := e.loginCookie()
	if v := e.vacation(c); v != nil {
		t.Fatalf("vacation before any = %+v", v)
	}
	for _, tc := range []struct{ start, end, detail string }{
		{"2026-05-10", "2026-05-09", "The last day can't be before the first."},
		{"2026-05-10", "2026-08-08", "A trip can be at most 90 days."},
		{"2027-05-02", "2027-05-03", "Pick dates within a year of today."},
		{"2026-01-01", "2026-01-30", "Pick dates within a year of today."},
	} {
		resp := e.call(c, http.MethodPut, "/api/v1/vacation", `{"starts_on":"`+tc.start+`","ends_on":"`+tc.end+`"}`)
		if got := expectProblem(t, resp, http.StatusBadRequest); got != tc.detail {
			t.Errorf("%s to %s: detail = %q", tc.start, tc.end, got)
		}
	}

	// A 90-day trip is fine, and a second trip replaces the first.
	e.setVacation(c, "2026-05-10", "2026-08-07")
	v := e.setVacation(c, "2026-05-03", "2026-05-06")
	if v.StartsOn.String() != "2026-05-03" || v.EndsOn.String() != "2026-05-06" || v.Status != apigen.Upcoming {
		t.Errorf("set = %+v", v)
	}
	if got := expectProblem(t, e.call(c, http.MethodPost, "/api/v1/vacation/return", `{"choice":"nothing"}`), http.StatusConflict); got != "The trip hasn't started yet. Change or cancel it instead." {
		t.Errorf("return before the trip: detail = %q", got)
	}
	for day, want := range map[int]apigen.VacationStatus{3: apigen.Away, 6: apigen.Away, 7: apigen.Back} {
		e.clock.t = e.clock.t.AddDate(0, 0, day-e.today(c).Date.Day())
		if got := e.vacation(c); got == nil || got.Status != want {
			t.Errorf("May %d: vacation = %+v, want %s", day, got, want)
		}
	}

	if resp := e.call(c, http.MethodDelete, "/api/v1/vacation", ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("cancel status = %d", resp.StatusCode)
	}
	if v := e.vacation(c); v != nil {
		t.Errorf("vacation after cancel = %+v", v)
	}
	if got := expectProblem(t, e.call(c, http.MethodPost, "/api/v1/vacation/return", `{"choice":"nothing"}`), http.StatusNotFound); got != "No vacation is set." {
		t.Errorf("return with no trip: detail = %q", got)
	}
	expectProblem(t, e.call(nil, http.MethodGet, "/api/v1/vacation", ""), http.StatusUnauthorized)
	expectProblem(t, e.call(nil, http.MethodPut, "/api/v1/vacation", `{"starts_on":"2026-05-03","ends_on":"2026-05-06"}`), http.StatusUnauthorized)
}

func TestVacationReturn(t *testing.T) {
	// Each case has a Fern watered every 3 days and fed every 14, both made on May 1,
	// a trip from May 3 to 6, and comes home on May 8.
	cases := []struct {
		name, body string
		logged     int
		want       string
	}{
		{"kept to schedule", `{"choice":"on_schedule"}`, 3,
			"fertilize/done@2026-05-03:Logged after vacation water/done@2026-05-03:Logged after vacation water/done@2026-05-06:Logged after vacation"},
		{"watered everything", `{"choice":"watered_on","date":"2026-05-02"}`, 1,
			"water/done@2026-05-02:Logged after vacation"},
		{"nothing was done", `{"choice":"nothing"}`, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t, envOptions{})
			c := e.loginCookie()
			p := e.newPlant(c, "Fern")
			e.newTask(c, p.Id, `{"kind":"water","interval_days":3}`)
			e.newTask(c, p.Id, `{"kind":"fertilize","interval_days":14}`)
			e.setVacation(c, "2026-05-03", "2026-05-06")
			e.clock.t = e.clock.t.AddDate(0, 0, 7)

			got := expectJSON[apigen.VacationReturned](t, e.call(c, http.MethodPost, "/api/v1/vacation/return", tc.body), http.StatusOK)
			if got.Logged != tc.logged {
				t.Errorf("logged = %d, want %d", got.Logged, tc.logged)
			}
			if h := e.history(c, p.Id); h != tc.want {
				t.Errorf("history = %s\nwant      %s", h, tc.want)
			}
			if v := e.vacation(c); v != nil {
				t.Errorf("trip still set after return: %+v", v)
			}
		})
	}
}

func TestVacationReturnWhileAway(t *testing.T) {
	// Coming home early logs the planned care up to yesterday.
	e := newEnv(t, envOptions{})
	c := e.loginCookie()
	p := e.newPlant(c, "Fern")
	e.newTask(c, p.Id, `{"kind":"water","interval_days":2}`)
	e.setVacation(c, "2026-05-02", "2026-05-20")
	e.clock.t = e.clock.t.AddDate(0, 0, 5) // May 6

	got := expectJSON[apigen.VacationReturned](t, e.call(c, http.MethodPost, "/api/v1/vacation/return", `{"choice":"on_schedule"}`), http.StatusOK)
	if h := e.history(c, p.Id); got.Logged != 2 || h != "water/done@2026-05-02:Logged after vacation water/done@2026-05-04:Logged after vacation" {
		t.Errorf("logged %d: %s", got.Logged, h)
	}
}

func TestVacationReturnWateredOn(t *testing.T) {
	e := newEnv(t, envOptions{})
	c := e.loginCookie()
	p := e.newPlant(c, "Fern")
	water := e.newTask(c, p.Id, `{"kind":"water","interval_days":3}`)
	q := e.newPlant(c, "Pothos")
	e.newTask(c, q.Id, `{"kind":"water","interval_days":7}`)
	e.setVacation(c, "2026-06-01", "2026-06-05")
	e.clock.t = e.clock.t.AddDate(0, 0, 36) // June 6

	for _, tc := range []struct{ body, detail string }{
		{`{"choice":"later"}`, "Choice must be on_schedule, watered_on or nothing."},
		{`{"choice":"watered_on"}`, "Pick the day everything was watered."},
		{`{"choice":"nothing","date":"2026-05-31"}`, "A date goes only with watered_on."},
		{`{"choice":"watered_on","date":"2026-06-07"}`, "That day hasn't happened yet."},
		{`{"choice":"watered_on","date":"2026-05-01"}`, "Pick a day no more than 30 days before the trip."},
	} {
		if got := expectProblem(t, e.call(c, http.MethodPost, "/api/v1/vacation/return", tc.body), http.StatusBadRequest); got != tc.detail {
			t.Errorf("%s: detail = %q", tc.body, got)
		}
	}

	// The Fern was already watered that day, so only the Pothos gets a log.
	e.clock.t = e.clock.t.AddDate(0, 0, -6) // May 31
	e.logEvent(c, water.Id, `{"kind":"done"}`)
	e.clock.t = e.clock.t.AddDate(0, 0, 6)
	got := expectJSON[apigen.VacationReturned](t, e.call(c, http.MethodPost, "/api/v1/vacation/return", `{"choice":"watered_on","date":"2026-05-31"}`), http.StatusOK)
	if got.Logged != 1 {
		t.Errorf("logged = %d, want 1", got.Logged)
	}
	if h := e.history(c, q.Id); h != "water/done@2026-05-31:Logged after vacation" {
		t.Errorf("Pothos history = %s", h)
	}
	if h := e.history(c, p.Id); h != "water/done@2026-05-31:" {
		t.Errorf("Fern history = %s", h)
	}
}

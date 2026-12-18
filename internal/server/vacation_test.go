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

// history lists the household's water care as "plant@date", oldest first.
func (e *env) history(c *http.Cookie, plants ...apigen.Plant) string {
	e.t.Helper()
	var out []string
	for _, p := range plants {
		list := expectJSON[apigen.CareEventList](e.t, e.call(c, http.MethodGet, "/api/v1/plants/"+p.Id+"/events", ""), http.StatusOK)
		for _, h := range list.Items {
			if h.Event.Note == "Logged after vacation" {
				out = append(out, p.Name+"@"+h.Event.LocalDate.String())
			}
		}
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

func TestVacationReturn(t *testing.T) {
	// Today is May 1. The trip is May 3 to 6, and the household is back on May 8.
	// Fern was watered today, so it falls due on May 4. Pothos is already overdue before
	// the trip. Cactus starts on May 5, during the trip.
	cases := []struct{ body, want string }{
		{`{"choice":"on_schedule"}`, "Cactus@2026-05-05 Fern@2026-05-04"},
		{`{"choice":"watered_on","date":"2026-05-02"}`, "Fern@2026-05-02 Pothos@2026-05-02"},
		{`{"choice":"nothing"}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.body, func(t *testing.T) {
			e := newEnv(t, envOptions{})
			c := e.loginCookie()
			fern, pothos, cactus := e.newPlant(c, "Fern"), e.newPlant(c, "Pothos"), e.newPlant(c, "Cactus")
			e.logEvent(c, e.newTask(c, fern.Id, `{"kind":"water","interval_days":3}`).Id, `{"kind":"done"}`)
			e.newTask(c, pothos.Id, `{"kind":"water","interval_days":7,"start_on":"2026-04-20"}`)
			e.newTask(c, cactus.Id, `{"kind":"water","interval_days":7,"start_on":"2026-05-05"}`)
			if resp := e.call(c, http.MethodPut, "/api/v1/vacation", `{"starts_on":"2026-05-03","ends_on":"2026-05-06"}`); resp.StatusCode != http.StatusOK {
				t.Fatalf("set vacation status = %d", resp.StatusCode)
			}
			e.clock.t = e.clock.t.AddDate(0, 0, 7)

			if resp := e.call(c, http.MethodPost, "/api/v1/vacation/return", tc.body); resp.StatusCode != http.StatusNoContent {
				t.Fatalf("return status = %d", resp.StatusCode)
			}
			if got := e.history(c, fern, pothos, cactus); got != tc.want {
				t.Errorf("logged %q, want %q", got, tc.want)
			}
			if v := e.vacation(c); v != nil {
				t.Errorf("trip still set after return: %+v", v)
			}
		})
	}
}

func TestVacationErrors(t *testing.T) {
	e := newEnv(t, envOptions{})
	c := e.loginCookie()
	for _, tc := range []struct {
		method, path, body string
		status             int
		detail             string
	}{
		{http.MethodPut, "/api/v1/vacation", `{"starts_on":"2026-05-10","ends_on":"2026-05-09"}`, http.StatusBadRequest, "The last day can't be before the first."},
		{http.MethodPost, "/api/v1/vacation/return", `{"choice":"nothing"}`, http.StatusNotFound, "No vacation is set."},
		{http.MethodPost, "/api/v1/vacation/return", `{"choice":"watered_on"}`, http.StatusBadRequest, "Pick the day everything was watered."},
		{http.MethodPost, "/api/v1/vacation/return", `{"choice":"watered_on","date":"2026-05-02"}`, http.StatusBadRequest, "That day hasn't happened yet."},
	} {
		if got := expectProblem(t, e.call(c, tc.method, tc.path, tc.body), tc.status); got != tc.detail {
			t.Errorf("%s: detail = %q, want %q", tc.body, got, tc.detail)
		}
	}
	expectProblem(t, e.call(nil, http.MethodGet, "/api/v1/vacation", ""), http.StatusUnauthorized)
}

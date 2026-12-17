import { describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { json, me, mockApi, renderApp } from "../test/render";

const today = { date: "2026-12-28", task_count: 1, overdue: [], due: [], upcoming: [] };
const trip = { starts_on: "2026-12-20", ends_on: "2026-12-27" };

function mockTrip(vacation: unknown, onReturn?: (body: unknown) => void) {
  let current = vacation;
  mockApi({
    "GET /api/v1/me": () => json(200, me),
    "GET /api/v1/today": () => json(200, today),
    "GET /api/v1/vacation": () => json(200, { vacation: current }),
    "POST /api/v1/vacation/return": async (req) => {
      onReturn?.(await req.json());
      current = null;
      return json(200, { logged: 3 });
    },
  });
}

describe("Vacation on Today", () => {
  it("mentions a trip that starts within a week", async () => {
    mockTrip({ starts_on: "2027-01-02", ends_on: "2027-01-05", status: "upcoming" });
    renderApp("/");
    expect(
      await screen.findByText("Trip from Jan 2, 2027 to Jan 5, 2027. Reminders pause while you're away."),
    ).toBeTruthy();
  });

  it("says nothing about a trip more than a week off", async () => {
    mockTrip({ starts_on: "2027-01-10", ends_on: "2027-01-15", status: "upcoming" });
    renderApp("/");
    expect(await screen.findByText("All caught up")).toBeTruthy();
    expect(screen.queryByText(/Trip from/)).toBeNull();
  });

  it("logs the trip as cared for on schedule", async () => {
    let sent: unknown;
    mockTrip({ ...trip, status: "back" }, (body) => (sent = body));
    renderApp("/");
    expect(await screen.findByRole("heading", { name: "Welcome back" })).toBeTruthy();
    expect(screen.getByText("How were the plants looked after from Dec 20 to Dec 27?")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: /Cared for on schedule/ }));
    expect(await screen.findByText("Welcome back. Logged 3 tasks from your trip.")).toBeTruthy();
    expect(sent).toEqual({ choice: "on_schedule" });
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Welcome back" })).toBeNull());
  });

  it("logs one watering on the day picked, the day before the trip by default", async () => {
    let sent: unknown;
    mockTrip({ ...trip, status: "back" }, (body) => (sent = body));
    renderApp("/");
    await userEvent.click(await screen.findByRole("button", { name: /Watered everything once/ }));
    const day = screen.getByLabelText("Day everything was watered") as HTMLInputElement;
    expect(day.value).toBe("2026-12-19");
    await userEvent.clear(day);
    await userEvent.type(day, "2026-12-23");
    await userEvent.click(screen.getByRole("button", { name: "Log watering" }));
    await waitFor(() => expect(sent).toEqual({ choice: "watered_on", date: "2026-12-23" }));
  });

  it("offers the choices early while away", async () => {
    let sent: unknown;
    mockTrip({ ...trip, ends_on: "2027-01-03", status: "away" }, (body) => (sent = body));
    renderApp("/");
    expect(await screen.findByText("You're away until Sun, Jan 3, 2027. Reminders are paused.")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "I'm back early" }));
    await userEvent.click(screen.getByRole("button", { name: /Nothing was done/ }));
    await waitFor(() => expect(sent).toEqual({ choice: "nothing" }));
  });
});

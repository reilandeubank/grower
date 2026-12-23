import { describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { json, me, mockApi, renderApp } from "../test/render";

const today = { date: "2026-12-28", task_count: 1, overdue: [], due: [], upcoming: [] };

function mockTrip(ends_on: string, onReturn?: (body: unknown) => void) {
  let current: unknown = { starts_on: "2026-12-20", ends_on };
  mockApi({
    "GET /api/v1/me": () => json(200, me),
    "GET /api/v1/today": () => json(200, today),
    "GET /api/v1/vacation": () => json(200, { vacation: current }),
    "POST /api/v1/vacation/return": async (req) => {
      onReturn?.(await req.json());
      current = null;
      return new Response(null, { status: 204 });
    },
  });
}

describe("Vacation on Today", () => {
  it("says nothing while the trip lasts", async () => {
    mockTrip("2026-12-28");
    renderApp("/");
    expect(await screen.findByText("All caught up")).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "Welcome back" })).toBeNull();
  });

  it("logs the trip as cared for on schedule", async () => {
    let sent: unknown;
    mockTrip("2026-12-27", (body) => (sent = body));
    renderApp("/");
    expect(await screen.findByText("How were the plants looked after from Dec 20 to Dec 27?")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: /Cared for on schedule/ }));
    await waitFor(() => expect(screen.queryByRole("heading", { name: "Welcome back" })).toBeNull());
    expect(sent).toEqual({ choice: "on_schedule" });
  });

  it("logs one watering on the day picked, the day before the trip by default", async () => {
    let sent: unknown;
    mockTrip("2026-12-27", (body) => (sent = body));
    renderApp("/");
    await userEvent.click(await screen.findByRole("button", { name: /Watered everything once/ }));
    const day = screen.getByLabelText("Day everything was watered") as HTMLInputElement;
    expect(day.value).toBe("2026-12-19");
    await userEvent.click(screen.getByRole("button", { name: "Log watering" }));
    await waitFor(() => expect(sent).toEqual({ choice: "watered_on", date: "2026-12-19" }));
  });
});

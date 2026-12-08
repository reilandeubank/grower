import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { json, me, mockApi, renderApp } from "../test/render";

const plant = {
  id: "p1",
  name: "Monstera",
  display_name: "Monstera",
  species: "",
  location_id: null,
  acquired_on: null,
  notes: "",
  archived: false,
  pot_type: null,
  pot_size_in: null,
  drainage: null,
  soil: "",
  cover: null,
  created_at: "2026-10-01T12:00:00Z",
};
const task = {
  id: "t1",
  plant_id: "p1",
  kind: "water",
  label: "",
  interval_days: 7,
  anchor: "from_completion",
  start_on: "2026-10-01",
  next_due: "2026-10-20",
  last_done: "2026-10-13" as string | null,
  seasonal: false,
  current_interval_days: 7,
};
const watered = {
  event: {
    id: "e1",
    task_id: "t1",
    kind: "done",
    local_date: "2026-10-13",
    snooze_until: null,
    reading: null,
    note: "",
    occurred_at: "2026-10-13T15:00:00Z",
  },
  task_kind: "water",
  task_label: "",
};

function setup(undoStatus = 200) {
  let history = [watered];
  let currentTask = task;
  const deleted: string[] = [];
  mockApi({
    "GET /api/v1/me": () => json(200, me),
    "GET /api/v1/locations": () => json(200, { items: [] }),
    "GET /api/v1/plants/p1": () => json(200, plant),
    "GET /api/v1/plants/p1/tasks": () => json(200, { items: [currentTask] }),
    "GET /api/v1/plants/p1/events": () => json(200, { items: history }),
    "GET /api/v1/today": () => json(200, { date: "2026-10-14", overdue: [], due: [], upcoming: [] }),
    "DELETE /api/v1/events/e1": () => {
      deleted.push("e1");
      if (undoStatus !== 200) return json(undoStatus, { title: "Internal Server Error", status: undoStatus });
      history = [];
      currentTask = { ...task, next_due: "2026-10-08", last_done: null };
      return json(200, currentTask);
    },
  });
  renderApp("/plants/p1");
  return deleted;
}

describe("Care history", () => {
  it("undoes an entry after asking in place, and the schedule refreshes", async () => {
    const deleted = setup();
    const undo = await screen.findByRole("button", { name: "Undo Watered, Oct 13" });

    // Asking first; Cancel puts the row back with focus on its button.
    await userEvent.click(undo);
    const question = screen.getByRole("group", { name: /^Undo Watered from Oct 13\?/ });
    expect(within(question).getByRole("button", { name: "Cancel" })).toBe(document.activeElement);
    await userEvent.click(within(question).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("group", { name: /^Undo Watered/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Undo Watered, Oct 13" })).toBe(document.activeElement);
    expect(deleted).toEqual([]);

    await userEvent.click(screen.getByRole("button", { name: "Undo Watered, Oct 13" }));
    await userEvent.click(
      within(screen.getByRole("group", { name: /^Undo Watered/ })).getByRole("button", { name: "Undo" }),
    );
    await waitFor(() => expect(deleted).toEqual(["e1"]));
    expect(await screen.findByText("No care logged yet.")).toBeTruthy();
    // The task's line comes from the refetched schedule.
    expect(await screen.findByText("Overdue 6 days")).toBeTruthy();
  });

  it("keeps the entry and says so when the undo fails", async () => {
    setup(500);
    await userEvent.click(await screen.findByRole("button", { name: "Undo Watered, Oct 13" }));
    const question = screen.getByRole("group", { name: /^Undo Watered/ });
    await userEvent.click(within(question).getByRole("button", { name: "Undo" }));
    expect(await within(question).findByRole("alert")).toBeTruthy();
    expect(within(question).getByRole("button", { name: "Undo" })).toBeTruthy();
  });
});

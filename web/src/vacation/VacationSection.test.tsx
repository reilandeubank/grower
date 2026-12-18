import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { json, me, mockApi, renderApp } from "../test/render";

const base = {
  "GET /api/v1/me": () => json(200, me),
  "GET /api/v1/storage": () =>
    json(200, { photo_count: 0, photo_bytes: 0, database_bytes: 1000, last_backup_at: null }),
  "GET /api/v1/plants": () => json(200, { items: [] }),
};

const section = async () => {
  const heading = await screen.findByRole("heading", { name: "Vacation" });
  return heading.closest("section") as HTMLElement;
};

describe("Vacation settings", () => {
  it("plans a trip, then cancels it", async () => {
    let sent: unknown;
    let cancelled: unknown;
    mockApi({
      ...base,
      "GET /api/v1/vacation": () => json(200, { vacation: null }),
      "PUT /api/v1/vacation": async (req) => json(200, (sent = await req.json())),
      "POST /api/v1/vacation/return": async (req) => {
        cancelled = await req.json();
        return new Response(null, { status: 204 });
      },
    });
    renderApp("/settings");
    const vacation = await section();
    await userEvent.click(await within(vacation).findByRole("button", { name: "Plan a trip" }));
    await userEvent.type(within(vacation).getByLabelText("First day away"), "2099-03-10");
    await userEvent.type(within(vacation).getByLabelText("Last day away"), "2099-03-14");
    await userEvent.click(within(vacation).getByRole("button", { name: "Save trip" }));
    expect(await within(vacation).findByText("Mar 10, 2099 to Mar 14, 2099")).toBeTruthy();
    expect(sent).toEqual({ starts_on: "2099-03-10", ends_on: "2099-03-14" });

    await userEvent.click(within(vacation).getByRole("button", { name: "Cancel trip" }));
    expect(await within(vacation).findByRole("button", { name: "Plan a trip" })).toBeTruthy();
    expect(cancelled).toEqual({ choice: "nothing" });
  });

  it("keeps this user's reminders during a trip", async () => {
    let saved: unknown;
    mockApi({
      ...base,
      "GET /api/v1/vacation": () => json(200, { vacation: null }),
      "PUT /api/v1/settings": async (req) => {
        saved = await req.json();
        return json(200, saved);
      },
    });
    renderApp("/settings");
    await userEvent.click(await screen.findByRole("switch", { name: /Keep my reminders during a trip/ }));
    await waitFor(() => expect(saved).toMatchObject({ vacation_reminders: true }));
  });
});

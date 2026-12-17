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
  it("plans a trip", async () => {
    let sent: unknown;
    mockApi({
      ...base,
      "GET /api/v1/vacation": () => json(200, { vacation: null }),
      "PUT /api/v1/vacation": async (req) => {
        sent = await req.json();
        return json(200, { ...(sent as object), status: "upcoming" });
      },
    });
    renderApp("/settings");
    const vacation = await section();
    await userEvent.click(await within(vacation).findByRole("button", { name: "Plan a trip" }));
    await userEvent.type(within(vacation).getByLabelText("First day away"), "2027-03-10");
    await userEvent.type(within(vacation).getByLabelText("Last day away"), "2027-03-09");
    await userEvent.click(within(vacation).getByRole("button", { name: "Save trip" }));
    expect(within(vacation).getByRole("alert").textContent).toBe("The last day can't be before the first.");

    const last = within(vacation).getByLabelText("Last day away");
    await userEvent.clear(last);
    await userEvent.type(last, "2027-03-14");
    await userEvent.click(within(vacation).getByRole("button", { name: "Save trip" }));
    expect(await within(vacation).findByText("Mar 10, 2027 to Mar 14, 2027")).toBeTruthy();
    expect(sent).toEqual({ starts_on: "2027-03-10", ends_on: "2027-03-14" });
  });

  it("shows the server's reason a trip can't be saved", async () => {
    mockApi({
      ...base,
      "GET /api/v1/vacation": () => json(200, { vacation: null }),
      "PUT /api/v1/vacation": () =>
        json(400, { title: "Bad request", status: 400, detail: "A trip can be at most 90 days." }),
    });
    renderApp("/settings");
    const vacation = await section();
    await userEvent.click(await within(vacation).findByRole("button", { name: "Plan a trip" }));
    await userEvent.type(within(vacation).getByLabelText("First day away"), "2027-03-10");
    await userEvent.type(within(vacation).getByLabelText("Last day away"), "2027-09-10");
    await userEvent.click(within(vacation).getByRole("button", { name: "Save trip" }));
    expect((await within(vacation).findByRole("alert")).textContent).toBe("A trip can be at most 90 days.");
  });

  it("cancels a trip after asking", async () => {
    let cancelled = false;
    mockApi({
      ...base,
      "GET /api/v1/vacation": () =>
        json(200, { vacation: { starts_on: "2027-03-10", ends_on: "2027-03-14", status: "upcoming" } }),
      "DELETE /api/v1/vacation": () => {
        cancelled = true;
        return new Response(null, { status: 204 });
      },
    });
    renderApp("/settings");
    const vacation = await section();
    await userEvent.click(await within(vacation).findByRole("button", { name: "Cancel trip" }));
    expect(within(vacation).getByText("Cancel this trip? Reminders carry on and nothing gets logged.")).toBeTruthy();
    await userEvent.click(within(vacation).getAllByRole("button", { name: "Cancel trip" }).at(-1)!);
    expect(await within(vacation).findByRole("button", { name: "Plan a trip" })).toBeTruthy();
    expect(cancelled).toBe(true);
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

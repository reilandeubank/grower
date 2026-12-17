import { describe, expect, it } from "vitest";
import { loggedMessage, tripDates, tripStatus } from "./copy";

const trip = { starts_on: "2026-12-20", ends_on: "2026-12-27" };

describe("vacation copy", () => {
  it("names the trip's days", () => {
    expect(tripDates(trip, "2026-12-17")).toBe("Dec 20 to Dec 27");
    expect(tripDates({ starts_on: "2026-12-30", ends_on: "2027-01-02" }, "2026-12-17")).toBe("Dec 30 to Jan 2, 2027");
    expect(tripDates({ starts_on: "2026-12-20", ends_on: "2026-12-20" }, "2026-12-17")).toBe("Dec 20");
  });

  it("says where the trip stands", () => {
    expect(tripStatus({ ...trip, status: "upcoming" }, "2026-12-17")).toBe("Starts in 3 days");
    expect(tripStatus({ ...trip, status: "upcoming" }, "2026-12-19")).toBe("Starts tomorrow");
    expect(tripStatus({ ...trip, status: "away" }, "2026-12-21")).toBe("Away now");
    expect(tripStatus({ ...trip, status: "back" }, "2026-12-28")).toBe("Back from your trip");
  });

  it("counts what was logged", () => {
    expect(loggedMessage(0)).toBe("Welcome back. Nothing was logged.");
    expect(loggedMessage(1)).toBe("Welcome back. Logged 1 task from your trip.");
    expect(loggedMessage(4)).toBe("Welcome back. Logged 4 tasks from your trip.");
  });
});

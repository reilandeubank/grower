import type { Vacation } from "../api/client";
import { daysBetween, formatDay } from "../lib/dates";

/** "Dec 20 to Dec 27", with years when they aren't this year's. */
export function tripDates(v: Pick<Vacation, "starts_on" | "ends_on">, today: string): string {
  if (v.starts_on === v.ends_on) return formatDay(v.starts_on, today);
  return `${formatDay(v.starts_on, today)} to ${formatDay(v.ends_on, today)}`;
}

/** Where the trip stands, in words: "Starts tomorrow", "Away now", "Back from your trip". */
export function tripStatus(v: Vacation, today: string): string {
  switch (v.status) {
    case "upcoming": {
      const days = daysBetween(today, v.starts_on);
      return days <= 1 ? "Starts tomorrow" : `Starts in ${days} days`;
    }
    case "away":
      return "Away now";
    case "back":
      return "Back from your trip";
  }
}

/** The toast after coming back: what got logged. */
export function loggedMessage(logged: number): string {
  if (logged === 0) return "Welcome back. Nothing was logged.";
  return `Welcome back. Logged ${logged} ${logged === 1 ? "task" : "tasks"} from your trip.`;
}

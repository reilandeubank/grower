import { useState, type FormEvent } from "react";
import { CalendarCheck, CircleSlash, Droplet, Plane } from "lucide-react";
import { problemMessage, type Vacation, type VacationReturn } from "../api/client";
import { Button, Choice, choiceStyles, ErrorText, TextField, useToast } from "../design";
import { addDays, daysBetween, formatWeekdayDay } from "../lib/dates";
import { loggedMessage, tripDates } from "./copy";
import { useReturnFromVacation, useVacation } from "./queries";
import styles from "./Vacation.module.css";

/** How soon before a trip Today mentions it. */
const MENTION_DAYS = 7;

const icon = (Icon: typeof Plane) => <Icon size={20} strokeWidth={1.75} aria-hidden="true" />;

/**
 * The trip on Today: a note before and during it, and once it's over, a card that asks how the
 * plants were looked after and logs that. Says nothing when there's no trip or it can't load.
 */
export function VacationCard({ date }: { date: string }) {
  const vacation = useVacation();
  const [backEarly, setBackEarly] = useState(false);
  const trip = vacation.data;
  if (!trip) return null;

  if (trip.status === "upcoming") {
    if (daysBetween(date, trip.starts_on) > MENTION_DAYS) return null;
    return (
      <p className={`t-caption ${styles.note}`}>
        {icon(Plane)}
        Trip from {tripDates(trip, date)}. Reminders pause while you're away.
      </p>
    );
  }

  if (trip.status === "away" && !backEarly) {
    return (
      <section className={styles.card} aria-label="Vacation">
        <p className={`t-body ${styles.status}`}>
          {icon(Plane)}
          You're away until {formatWeekdayDay(trip.ends_on, date)}. Reminders are paused.
        </p>
        <div>
          <Button variant="secondary" onClick={() => setBackEarly(true)}>
            I'm back early
          </Button>
        </div>
      </section>
    );
  }

  return (
    <section className={styles.card} aria-labelledby="vacation-back">
      <div>
        <h2 id="vacation-back" className="t-heading">
          Welcome back
        </h2>
        <p className="t-body">How were the plants looked after from {tripDates(trip, date)}?</p>
      </div>
      <ReturnChoices trip={trip} today={date} />
    </section>
  );
}

function ReturnChoices({ trip, today }: { trip: Vacation; today: string }) {
  const back = useReturnFromVacation();
  const toast = useToast();
  const [picking, setPicking] = useState(false);
  const [wateredOn, setWateredOn] = useState(() => minDate(addDays(trip.starts_on, -1), today));

  const finish = (body: VacationReturn) =>
    back.mutate(body, {
      onSuccess: (logged) => toast({ message: loggedMessage(logged) }),
    });
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (wateredOn) finish({ choice: "watered_on", date: wateredOn });
  };
  const busy = back.isPending;

  return (
    <>
      <ul className={choiceStyles.choices}>
        <li>
          <button
            type="button"
            className={choiceStyles.choice}
            disabled={busy}
            onClick={() => finish({ choice: "on_schedule" })}
          >
            <Choice
              icon={icon(CalendarCheck)}
              title="Cared for on schedule"
              detail="Log each task as done on the days it was due."
            />
          </button>
        </li>
        <li>
          <button
            type="button"
            className={choiceStyles.choice}
            aria-pressed={picking}
            disabled={busy}
            onClick={() => setPicking((p) => !p)}
          >
            <Choice
              icon={icon(Droplet)}
              title="Watered everything once"
              detail="Pick the day, and each plant gets a watering logged."
            />
          </button>
        </li>
        <li>
          <button
            type="button"
            className={choiceStyles.choice}
            disabled={busy}
            onClick={() => finish({ choice: "nothing" })}
          >
            <Choice
              icon={icon(CircleSlash)}
              title="Nothing was done"
              detail="Log nothing. Anything overdue shows up below."
            />
          </button>
        </li>
      </ul>
      {picking && (
        <form className={styles.stack} onSubmit={submit}>
          <TextField
            label="Day everything was watered"
            type="date"
            value={wateredOn}
            max={today}
            required
            onChange={(e) => setWateredOn(e.target.value)}
          />
          <div className={styles.buttons}>
            <Button type="submit" icon={icon(Droplet)} loading={busy}>
              Log watering
            </Button>
          </div>
        </form>
      )}
      {back.isError && <ErrorText>{problemMessage(back.error)}</ErrorText>}
    </>
  );
}

const minDate = (a: string, b: string) => (a < b ? a : b);

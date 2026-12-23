import { useState, type FormEvent } from "react";
import { CalendarCheck, CircleSlash, Droplet } from "lucide-react";
import { problemMessage, type Vacation, type VacationReturn } from "../api/client";
import { Button, Choice, choiceStyles, ErrorText, TextField } from "../design";
import { addDays, formatDay } from "../lib/dates";
import { useReturnFromVacation, useVacation } from "./queries";
import styles from "./Vacation.module.css";

const icon = (Icon: typeof Droplet) => <Icon size={20} strokeWidth={1.75} aria-hidden="true" />;

/** Once a trip is over, asks on Today how the plants were looked after, and logs that. */
export function VacationCard({ date }: { date: string }) {
  const trip = useVacation().data;
  if (!trip || date <= trip.ends_on) return null;
  return (
    <section className={styles.card} aria-labelledby="vacation-back">
      <div>
        <h2 id="vacation-back" className="t-heading">
          Welcome back
        </h2>
        <p className="t-body">
          How were the plants looked after from {formatDay(trip.starts_on, date)} to {formatDay(trip.ends_on, date)}?
        </p>
      </div>
      <ReturnChoices trip={trip} today={date} />
    </section>
  );
}

function ReturnChoices({ trip, today }: { trip: Vacation; today: string }) {
  const back = useReturnFromVacation();
  const [picking, setPicking] = useState(false);
  const [wateredOn, setWateredOn] = useState(() => addDays(trip.starts_on, -1));
  const busy = back.isPending;

  const choice = (title: string, detail: string, Icon: typeof Droplet, body?: VacationReturn) => (
    <li>
      <button
        type="button"
        className={choiceStyles.choice}
        aria-pressed={body ? undefined : picking}
        disabled={busy}
        onClick={() => (body ? back.mutate(body) : setPicking((p) => !p))}
      >
        <Choice icon={icon(Icon)} title={title} detail={detail} />
      </button>
    </li>
  );
  const submit = (e: FormEvent) => {
    e.preventDefault();
    back.mutate({ choice: "watered_on", date: wateredOn });
  };

  return (
    <>
      <ul className={choiceStyles.choices}>
        {choice("Cared for on schedule", "Log each task as done on the days it was due.", CalendarCheck, {
          choice: "on_schedule",
        })}
        {choice("Watered everything once", "Pick the day, and each plant gets a watering logged.", Droplet)}
        {choice("Nothing was done", "Log nothing. Anything overdue shows up below.", CircleSlash, {
          choice: "nothing",
        })}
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
          <Button type="submit" icon={icon(Droplet)} loading={busy}>
            Log watering
          </Button>
        </form>
      )}
      {back.isError && <ErrorText>{problemMessage(back.error)}</ErrorText>}
    </>
  );
}

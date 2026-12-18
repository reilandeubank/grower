import { useState, type FormEvent } from "react";
import { Plane } from "lucide-react";
import { problemMessage, type Vacation } from "../api/client";
import { useCurrentUser } from "../auth/useCurrentUser";
import { Button, ErrorText, Switch, TextField } from "../design";
import { deviceToday, formatDay } from "../lib/dates";
import { useUpdateSettings } from "../settings/queries";
import settingsStyles from "../routes/Settings.module.css";
import { useReturnFromVacation, useSetVacation, useVacation } from "./queries";
import styles from "./Vacation.module.css";

/** The household's trip: plan, change or cancel it, and whether this user's reminders keep coming. */
export function VacationSection() {
  const vacation = useVacation();
  const [editing, setEditing] = useState(false);
  const trip = vacation.data;

  return (
    <div className={settingsStyles.card}>
      <div className={`${settingsStyles.row} ${settingsStyles.block}`}>
        {vacation.isError ? (
          <ErrorText>Couldn't load the trip. Check your connection, then try again.</ErrorText>
        ) : editing ? (
          <TripForm trip={trip ?? null} onDone={() => setEditing(false)} />
        ) : trip ? (
          <TripSummary trip={trip} onChange={() => setEditing(true)} />
        ) : (
          <div className={styles.stack}>
            <p className={`t-caption ${settingsStyles.muted}`}>
              While you're away, daily reminders pause for everyone. When you're back, Today asks how the plants were
              looked after.
            </p>
            <Button
              variant="secondary"
              icon={<Plane size={20} strokeWidth={1.75} aria-hidden="true" />}
              disabled={vacation.isPending}
              onClick={() => setEditing(true)}
            >
              Plan a trip
            </Button>
          </div>
        )}
      </div>
      <KeepReminders />
    </div>
  );
}

function TripSummary({ trip, onChange }: { trip: Vacation; onChange: () => void }) {
  const cancel = useReturnFromVacation();
  const today = deviceToday();
  const over = today > trip.ends_on;
  return (
    <div className={styles.stack}>
      <div>
        <p className="t-body-strong">
          {formatDay(trip.starts_on, today)} to {formatDay(trip.ends_on, today)}
        </p>
        {over && (
          <p className={`t-caption ${settingsStyles.muted}`}>Over. Today asks how the plants were looked after.</p>
        )}
      </div>
      {!over && (
        <Button variant="secondary" onClick={onChange}>
          Change dates
        </Button>
      )}
      <Button variant="secondary" loading={cancel.isPending} onClick={() => cancel.mutate({ choice: "nothing" })}>
        Cancel trip
      </Button>
      {cancel.isError && <ErrorText>{problemMessage(cancel.error)}</ErrorText>}
    </div>
  );
}

function TripForm({ trip, onDone }: { trip: Vacation | null; onDone: () => void }) {
  const save = useSetVacation();
  const [start, setStart] = useState(trip?.starts_on ?? "");
  const [end, setEnd] = useState(trip?.ends_on ?? "");

  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate({ starts_on: start, ends_on: end }, { onSuccess: onDone });
  };

  return (
    <form className={styles.stack} onSubmit={submit}>
      <TextField label="First day away" type="date" value={start} required onChange={(e) => setStart(e.target.value)} />
      <TextField
        label="Last day away"
        type="date"
        value={end}
        min={start || undefined}
        required
        onChange={(e) => setEnd(e.target.value)}
      />
      {save.isError && <ErrorText>{problemMessage(save.error)}</ErrorText>}
      <Button type="submit" loading={save.isPending}>
        Save trip
      </Button>
      <Button variant="ghost" onClick={onDone} disabled={save.isPending}>
        Cancel
      </Button>
    </form>
  );
}

/** Saved as soon as it's flipped, like the other settings. */
function KeepReminders() {
  const me = useCurrentUser();
  const save = useUpdateSettings();
  const saved = me.settings.vacation_reminders ?? false;
  return (
    <>
      <Switch
        className={settingsStyles.row}
        label="Keep my reminders during a trip"
        description="Reminders pause for everyone while away. Turn this on to keep getting yours."
        checked={save.isPending ? (save.variables.vacation_reminders ?? saved) : saved}
        busy={save.isPending}
        onChange={(vacation_reminders) => save.mutate({ vacation_reminders })}
      />
      {save.isError && <ErrorText>Couldn't save that. Check your connection, then try again.</ErrorText>}
    </>
  );
}

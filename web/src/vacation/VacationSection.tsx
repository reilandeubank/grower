import { useState, type FormEvent } from "react";
import { Plane } from "lucide-react";
import { problemMessage, type Vacation } from "../api/client";
import { useCurrentUser } from "../auth/useCurrentUser";
import { Button, ConfirmButton, ErrorText, Switch, TextField } from "../design";
import { deviceToday } from "../lib/dates";
import { useUpdateSettings } from "../settings/queries";
import settingsStyles from "../routes/Settings.module.css";
import { tripDates, tripStatus } from "./copy";
import { useCancelVacation, useSetVacation, useVacation } from "./queries";
import styles from "./Vacation.module.css";

/** The household's trip: plan, change or cancel it, and whether this user's reminders keep coming. */
export function VacationSection() {
  const vacation = useVacation();
  const [editing, setEditing] = useState(false);
  const trip = vacation.data;

  return (
    <div className={settingsStyles.card}>
      <div className={`${settingsStyles.row} ${settingsStyles.block}`}>
        {vacation.isPending ? (
          <p className={`t-caption ${settingsStyles.muted}`}>Checking for a trip…</p>
        ) : vacation.isError ? (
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
  const cancel = useCancelVacation();
  const today = deviceToday();
  return (
    <div className={styles.stack}>
      <div>
        <p className="t-body-strong">{tripDates(trip, today)}</p>
        <p className={`t-caption ${settingsStyles.muted} ${styles.status}`}>
          <Plane size={16} strokeWidth={1.75} aria-hidden="true" />
          {tripStatus(trip, today)}
        </p>
      </div>
      <Button variant="secondary" onClick={onChange}>
        Change dates
      </Button>
      <ConfirmButton
        label="Cancel trip"
        question="Cancel this trip? Reminders carry on and nothing gets logged."
        confirmLabel="Cancel trip"
        loading={cancel.isPending}
        onConfirm={() => cancel.mutate()}
      />
      {cancel.isError && <ErrorText>{problemMessage(cancel.error)}</ErrorText>}
    </div>
  );
}

function TripForm({ trip, onDone }: { trip: Vacation | null; onDone: () => void }) {
  const save = useSetVacation();
  const [start, setStart] = useState(trip?.starts_on ?? "");
  const [end, setEnd] = useState(trip?.ends_on ?? "");
  const [error, setError] = useState<string>();

  const message = error ?? (save.isError ? problemMessage(save.error) : undefined);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (!start || !end) return setError("Pick the first and last days away.");
    if (end < start) return setError("The last day can't be before the first.");
    setError(undefined);
    save.mutate({ starts_on: start, ends_on: end }, { onSuccess: onDone });
  };

  return (
    <form className={styles.stack} onSubmit={submit} noValidate>
      <TextField label="First day away" type="date" value={start} onChange={(e) => setStart(e.target.value)} />
      <TextField
        label="Last day away"
        type="date"
        value={end}
        min={start || undefined}
        onChange={(e) => setEnd(e.target.value)}
      />
      {message && <ErrorText>{message}</ErrorText>}
      <div className={styles.buttons}>
        <Button variant="ghost" onClick={onDone} disabled={save.isPending}>
          Cancel
        </Button>
        <Button type="submit" loading={save.isPending}>
          Save trip
        </Button>
      </div>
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

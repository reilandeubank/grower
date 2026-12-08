import { useEffect, useId, useRef, useState } from "react";
import { CircleAlert, Undo2 } from "lucide-react";
import { problemMessage, type HistoryEntry } from "../api/client";
import { Button, ErrorText, IconButton, TaskIcon } from "../design";
import { formatDay } from "../lib/dates";
import { historyLine, undoEventQuestion } from "./copy";
import { useUndoEvent } from "./queries";
import styles from "./HistoryRow.module.css";

export interface HistoryRowProps {
  entry: HistoryEntry;
  plantId: string;
  today: string;
}

/**
 * One logged event in a plant's History, with an Undo that asks in place first.
 * Once undone the row leaves the list, since History doesn't show undone events.
 */
export function HistoryRow({ entry, plantId, today }: HistoryRowProps) {
  const undo = useUndoEvent(plantId);
  const [asking, setAsking] = useState(false);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const cancelRef = useRef<HTMLButtonElement>(null);
  const wasAsking = useRef(false);
  const questionId = useId();

  // Move focus into the question, and back to the trigger on cancel.
  useEffect(() => {
    if (asking) cancelRef.current?.focus();
    else if (wasAsking.current) triggerRef.current?.focus();
    wasAsking.current = asking;
  }, [asking]);

  const line = historyLine(entry, today);
  const day = formatDay(entry.event.local_date, today);
  const icon = <TaskIcon kind={entry.task_kind} check={entry.event.kind === "checked"} />;

  if (asking) {
    return (
      <li className={`t-body ${styles.asking}`} role="group" aria-labelledby={questionId}>
        <p id={questionId} className={styles.question}>
          <CircleAlert size={20} strokeWidth={1.75} aria-hidden="true" />
          {undoEventQuestion(entry, today)}
        </p>
        {undo.isError && <ErrorText>{problemMessage(undo.error)}</ErrorText>}
        <div className={styles.buttons}>
          <Button
            ref={cancelRef}
            variant="secondary"
            onClick={() => {
              undo.reset();
              setAsking(false);
            }}
            disabled={undo.isPending}
          >
            Cancel
          </Button>
          <Button
            variant="danger"
            icon={<Undo2 size={20} strokeWidth={1.75} aria-hidden="true" />}
            loading={undo.isPending}
            onClick={() => undo.mutate(entry.event.id)}
          >
            Undo
          </Button>
        </div>
      </li>
    );
  }

  return (
    <li className={`t-body ${styles.row}`}>
      {icon}
      <span className={styles.text}>
        {line}
        <span className={styles.muted}> · {day}</span>
      </span>
      <IconButton
        ref={triggerRef}
        aria-label={`Undo ${line}, ${day}`}
        icon={<Undo2 size={20} strokeWidth={1.75} />}
        onClick={() => setAsking(true)}
      />
    </li>
  );
}

package db

import (
	"context"
	"fmt"
)

// Maintain runs SQLite's periodic upkeep on the writer connection (docs/architecture.md, Data):
//
//   - PRAGMA optimize refreshes the query planner's statistics where SQLite thinks they
//     would help. SQLite recommends it periodically on long-lived connections.
//   - PRAGMA wal_checkpoint(TRUNCATE) copies the write-ahead log into the database and
//     empties it. Automatic checkpoints keep the log from growing without bound but never
//     shrink the file, so after a burst of writes it would stay at its high-water mark.
//
// The checkpoint can't finish while a reader is mid-transaction; truncated is then false
// and the next run tries again.
func (d *DB) Maintain(ctx context.Context) (truncated bool, err error) {
	if _, err := d.Write.ExecContext(ctx, "PRAGMA optimize"); err != nil {
		return false, fmt.Errorf("pragma optimize: %w", err)
	}
	// One row: busy (1 if a reader or writer blocked it), WAL frames, frames checkpointed.
	var busy, logFrames, checkpointed int
	if err := d.Write.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logFrames, &checkpointed); err != nil {
		return false, fmt.Errorf("wal checkpoint: %w", err)
	}
	return busy == 0, nil
}

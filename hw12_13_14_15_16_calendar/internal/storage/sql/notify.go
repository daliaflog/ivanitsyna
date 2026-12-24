package sqlstorage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/notify"
)

// Purge удаляет события старше указанной даты.
func (s *Storage) Purge(ctx context.Context, before time.Time) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM events WHERE ends < $1", before)
	return err
}

// Dispatch выбирает одно событие, о котором пора напомнить, и передаёт уведомление на отправку.
func (s *Storage) Dispatch(ctx context.Context, now time.Time, publish func(notify.Message) error) (bool, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}

	defer tx.Rollback()

	var m notify.Message

	err = tx.QueryRowContext(ctx, `SELECT id,title,owner_id,starts FROM events
 WHERE NOT queued AND reminder_ns IS NOT NULL AND ends > $1
 AND starts - reminder_ns / 1000 * interval '1 microsecond' <= $1
 ORDER BY starts,id LIMIT 1 FOR UPDATE SKIP LOCKED`, now).Scan(&m.ID, &m.Title, &m.UserID, &m.Start)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err = publish(m); err != nil {
		return false, err
	}

	if _, err = tx.ExecContext(ctx, "UPDATE events SET queued=true WHERE id=$1", m.ID); err != nil {
		return false, err
	}

	return true, tx.Commit()
}

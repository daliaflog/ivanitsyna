package sqlstorage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/daliaflog/ivanitsyna/hw12_13_14_15_16_calendar/internal/storage"
	"github.com/lib/pq"
)

type Storage struct{ DB *sql.DB }

// Open подключается к базе данных PostgreSQL.
func Open(ctx context.Context, dsn string) (*Storage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return &Storage{db}, nil
}

const columns = "id,title,owner_id,description,starts,ends,reminder_ns"

// Create добавляет событие в календарь.
func (s *Storage) Create(ctx context.Context, e storage.Event) error {
	return s.save(ctx, e, "INSERT INTO events ("+columns+") VALUES ($1,$2,$3,$4,$5,$6,$7)")
}

// Update изменяет существующее событие.
func (s *Storage) Update(ctx context.Context, e storage.Event) error {
	return s.save(ctx, e, `UPDATE events SET title=$2,description=$4,
 starts=$5,ends=$6,reminder_ns=$7 WHERE id=$1 AND owner_id=$3`)
}

func (s *Storage) save(ctx context.Context, e storage.Event, query string) error {
	if err := e.Validate(); err != nil {
		return err
	}

	return changed(s.DB.ExecContext(ctx, query, e.ID, e.Title, e.UserID, e.Description, e.Start, e.End, e.RemindBefore))
}

func changed(result sql.Result, err error) error {
	var pg *pq.Error

	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return storage.ErrDuplicate
		case "23P01":
			return storage.ErrBusy
		}
	}

	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return storage.ErrMissing
	}

	return err
}

// Delete удаляет событие по его идентификатору.
func (s *Storage) Delete(ctx context.Context, id, userID string) error {
	return changed(s.DB.ExecContext(ctx, "DELETE FROM events WHERE id=$1 AND owner_id=$2", id, userID))
}

// List возвращает события за указанный промежуток времени.
func (s *Storage) List(ctx context.Context, from, to time.Time) ([]storage.Event, error) {
	rows, err := s.DB.QueryContext(ctx,
		"SELECT "+columns+" FROM events WHERE starts >= $1 AND starts < $2 ORDER BY starts,id", from, to)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	list := []storage.Event{}

	for rows.Next() {
		var e storage.Event

		if err = rows.Scan(&e.ID, &e.Title, &e.UserID, &e.Description, &e.Start, &e.End, &e.RemindBefore); err != nil {
			return nil, err
		}

		list = append(list, e)
	}

	return list, rows.Err()
}

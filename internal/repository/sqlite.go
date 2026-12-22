package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/Tigr195/Aibolit/internal/domain"
)

const schema = `
CREATE TABLE IF NOT EXISTS schedules (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id         TEXT      NOT NULL,
	medicine        TEXT      NOT NULL,
	frequency_hours INTEGER   NOT NULL,
	duration_days   INTEGER   NOT NULL,
	created_at      TIMESTAMP NOT NULL
);
`

type Storage struct{ db *sql.DB }

func New(path string) (*Storage, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

func (s *Storage) Close() error { return s.db.Close() }

func (s *Storage) Create(ctx context.Context, sch domain.Schedule) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO schedules (user_id, medicine, frequency_hours, duration_days, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		sch.UserID, sch.Medicine, sch.FrequencyHours, sch.DurationDays, sch.CreatedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Storage) GetByID(ctx context.Context, userID string, id int64) (domain.Schedule, error) {
	var sch domain.Schedule
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, medicine, frequency_hours, duration_days, created_at
		 FROM schedules WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&sch.ID, &sch.UserID, &sch.Medicine, &sch.FrequencyHours, &sch.DurationDays, &sch.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Schedule{}, domain.ErrNotFound
	}
	return sch, err
}

func (s *Storage) ListByUser(ctx context.Context, userID string) ([]domain.Schedule, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, medicine, frequency_hours, duration_days, created_at
		 FROM schedules WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Schedule
	for rows.Next() {
		var sch domain.Schedule
		if err := rows.Scan(&sch.ID, &sch.UserID, &sch.Medicine, &sch.FrequencyHours, &sch.DurationDays, &sch.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, sch)
	}
	return list, rows.Err()
}

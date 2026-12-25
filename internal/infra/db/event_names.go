package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
)

func (r *PostgresGuestReadModelRepository) SaveEventName(ctx context.Context, eventID, name string) error {
	if _, err := Executor(ctx, r.db).ExecContext(ctx, `
		INSERT INTO guest_event_names (event_id, name)
		VALUES ($1, $2)
		ON CONFLICT (event_id) DO UPDATE
		SET name = EXCLUDED.name,
			updated_at = now()`,
		eventID, name); err != nil {
		return fmt.Errorf("upsert event name: %w", err)
	}

	return nil
}

func (r *PostgresGuestReadModelRepository) FindEventName(ctx context.Context, eventID string) (string, error) {
	var name string

	err := sqlx.GetContext(ctx, Executor(ctx, r.db), &name, `
		SELECT name
		FROM guest_event_names
		WHERE event_id = $1`, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("select event name: %w", err)
	}

	return name, nil
}

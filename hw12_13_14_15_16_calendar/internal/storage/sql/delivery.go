package sqlstorage

import "context"

// Delivered сохраняет время доставки уведомления для указанного события.
func (s *Storage) Delivered(ctx context.Context, id string) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO deliveries(event_id) VALUES ($1)
 ON CONFLICT(event_id) DO UPDATE SET delivered_at=now()`, id)

	return err
}

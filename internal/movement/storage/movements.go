package storage

import (
	"context"

	"museum/internal/movement/models"

	"github.com/pkg/errors"
)

func (storage *MovementStorage) CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*models.Movement, error) {
	query := `
		INSERT INTO movements (item_id, from_storage_id, to_storage_id, moved_at, reason)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, item_id, from_storage_id, to_storage_id, moved_at, reason
	`

	var movement models.Movement
	err := storage.db.QueryRow(ctx, query, int64(itemID), int64(fromStorageID), int64(toStorageID), movedAt, reason).
		Scan(&movement.ID, &movement.ItemID, &movement.FromStorageID, &movement.ToStorageID, &movement.MovedAt, &movement.Reason)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка регистрации перемещения")
	}

	return &movement, nil
}

func (storage *MovementStorage) GetMovementsByItem(ctx context.Context, itemID uint64) ([]*models.Movement, error) {
	query := `
		SELECT id, item_id, from_storage_id, to_storage_id, moved_at, reason
		FROM movements
		WHERE item_id = $1
		ORDER BY id
	`

	rows, err := storage.db.Query(ctx, query, int64(itemID))
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения истории перемещений")
	}
	defer rows.Close()

	var movements []*models.Movement
	for rows.Next() {
		var movement models.Movement
		err := rows.Scan(&movement.ID, &movement.ItemID, &movement.FromStorageID, &movement.ToStorageID, &movement.MovedAt, &movement.Reason)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка чтения строки перемещения")
		}
		movements = append(movements, &movement)
	}

	return movements, nil
}

func (storage *MovementStorage) GetAllMovements(ctx context.Context) ([]*models.Movement, error) {
	query := `
		SELECT id, item_id, from_storage_id, to_storage_id, moved_at, reason
		FROM movements
		ORDER BY id
	`

	rows, err := storage.db.Query(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения списка перемещений")
	}
	defer rows.Close()

	var movements []*models.Movement
	for rows.Next() {
		var movement models.Movement
		err := rows.Scan(&movement.ID, &movement.ItemID, &movement.FromStorageID, &movement.ToStorageID, &movement.MovedAt, &movement.Reason)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка чтения строки перемещения")
		}
		movements = append(movements, &movement)
	}

	return movements, nil
}

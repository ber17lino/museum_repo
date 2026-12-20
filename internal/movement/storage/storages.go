package storage

import (
	"context"
	"fmt"

	"museum/internal/movement/models"

	"github.com/jackc/pgx/v5"
	"github.com/pkg/errors"
)

func (storage *MovementStorage) CreateStorage(ctx context.Context, name string, description string) (*models.Storage, error) {
	query := `
		INSERT INTO storages (name, description)
		VALUES ($1, $2)
		RETURNING id, name, description
	`

	var storageInfo models.Storage
	err := storage.db.QueryRow(ctx, query, name, description).
		Scan(&storageInfo.ID, &storageInfo.Name, &storageInfo.Description)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка создания места хранения")
	}

	return &storageInfo, nil
}

func (storage *MovementStorage) UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*models.Storage, error) {
	query := `
		UPDATE storages
		SET name = $1, description = $2
		WHERE id = $3
		RETURNING id, name, description
	`

	var storageInfo models.Storage
	err := storage.db.QueryRow(ctx, query, name, description, int64(storageID)).
		Scan(&storageInfo.ID, &storageInfo.Name, &storageInfo.Description)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("место хранения не найдено")
		}
		return nil, errors.Wrap(err, "ошибка обновления места хранения")
	}

	return &storageInfo, nil
}

func (storage *MovementStorage) GetStorages(ctx context.Context) ([]*models.Storage, error) {
	query := `
		SELECT id, name, description
		FROM storages
		ORDER BY id
	`

	rows, err := storage.db.Query(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения списка мест хранения")
	}
	defer rows.Close()

	var storages []*models.Storage
	for rows.Next() {
		var storageInfo models.Storage
		err := rows.Scan(&storageInfo.ID, &storageInfo.Name, &storageInfo.Description)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка чтения строки места хранения")
		}
		storages = append(storages, &storageInfo)
	}

	return storages, nil
}

func (storage *MovementStorage) GetStorageByID(ctx context.Context, storageID uint64) (*models.Storage, error) {
	query := `
		SELECT id, name, description
		FROM storages
		WHERE id = $1
	`

	var storageInfo models.Storage
	err := storage.db.QueryRow(ctx, query, int64(storageID)).
		Scan(&storageInfo.ID, &storageInfo.Name, &storageInfo.Description)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("место хранения не найдено")
		}
		return nil, errors.Wrap(err, "ошибка чтения места хранения")
	}

	return &storageInfo, nil
}

package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type MovementStorage struct {
	db *pgxpool.Pool
}

func NewMovementStorage(connString string) (*MovementStorage, error) {
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига бд")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к бд")
	}

	storage := &MovementStorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (storage *MovementStorage) initTables() error {
	storagesQuery := `
		CREATE TABLE IF NOT EXISTS storages (
			id SERIAL PRIMARY KEY,
			name VARCHAR(200) NOT NULL,
			description TEXT NOT NULL
		)`

	_, err := storage.db.Exec(context.Background(), storagesQuery)
	if err != nil {
		return errors.Wrap(err, "ошибка создания таблицы storages")
	}

	movementsQuery := `
		CREATE TABLE IF NOT EXISTS movements (
			id SERIAL PRIMARY KEY,
			item_id BIGINT NOT NULL,
			from_storage_id BIGINT NOT NULL,
			to_storage_id BIGINT NOT NULL,
			moved_at VARCHAR(50) NOT NULL,
			reason TEXT NOT NULL
		)`

	_, err = storage.db.Exec(context.Background(), movementsQuery)
	if err != nil {
		return errors.Wrap(err, "ошибка создания таблицы movements")
	}

	return nil
}

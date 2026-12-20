package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига бд")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к бд")
	}

	storage := &PGstorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (storage *PGstorage) initTables() error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			%s BIGINT PRIMARY KEY,
			%s VARCHAR(200) NOT NULL,
			%s BIGINT NOT NULL,
			%s BOOLEAN NOT NULL,
			%s VARCHAR(200) NOT NULL,
			%s VARCHAR(200) NOT NULL,
			%s VARCHAR(100) NOT NULL,
			%s VARCHAR(200) NOT NULL,
			%s VARCHAR(200) NOT NULL,
			%s TEXT NOT NULL
		)`, tableName, idColumnName, nameColumnName, storageIDColumnName, archivedColumnName,
		materialColumnName, dimensionsColumnName, weightColumnName, periodColumnName,
		conditionColumnName, additionalInfoColumnName)

	_, err := storage.db.Exec(context.Background(), query)
	if err != nil {
		return errors.Wrap(err, "ошибка создания таблицы museum_items")
	}

	return nil
}

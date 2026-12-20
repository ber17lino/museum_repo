package pgstorage

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
)

func (storage *PGstorage) UpdateItemStorage(ctx context.Context, itemID uint64, storageID uint64) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET %s = $1
		WHERE %s = $2
	`, tableName, storageIDColumnName, idColumnName)

	_, err := storage.db.Exec(ctx, query, int64(storageID), int64(itemID))
	if err != nil {
		return errors.Wrap(err, "ошибка обновления местонахождения предмета")
	}

	return nil
}

func (storage *PGstorage) UpdateItemArchived(ctx context.Context, itemID uint64, archived bool) error {
	query := fmt.Sprintf(`
		UPDATE %s
		SET %s = $1
		WHERE %s = $2
	`, tableName, archivedColumnName, idColumnName)

	_, err := storage.db.Exec(ctx, query, archived, int64(itemID))
	if err != nil {
		return errors.Wrap(err, "ошибка архивирования предмета")
	}

	return nil
}

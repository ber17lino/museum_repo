package pgstorage

import (
	"context"
	"fmt"

	"museum/internal/models"

	"github.com/pkg/errors"
)

func (storage *PGstorage) UpsertItems(ctx context.Context, items []*models.MuseumItem) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (%s) DO UPDATE SET
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s,
			%s = EXCLUDED.%s
	`, tableName, idColumnName, nameColumnName, storageIDColumnName, archivedColumnName,
		materialColumnName, dimensionsColumnName, weightColumnName, periodColumnName,
		conditionColumnName, additionalInfoColumnName,
		idColumnName,
		nameColumnName, nameColumnName,
		storageIDColumnName, storageIDColumnName,
		archivedColumnName, archivedColumnName,
		materialColumnName, materialColumnName,
		dimensionsColumnName, dimensionsColumnName,
		weightColumnName, weightColumnName,
		periodColumnName, periodColumnName,
		conditionColumnName, conditionColumnName,
		additionalInfoColumnName, additionalInfoColumnName)

	for _, item := range items {
		_, err := storage.db.Exec(ctx, query,
			int64(item.ID), item.Name, int64(item.StorageID), item.Archived,
			item.Material, item.Dimensions, item.Weight, item.Period,
			item.Condition, item.AdditionalInfo)
		if err != nil {
			return errors.Wrap(err, "ошибка сохранения музейного предмета")
		}
	}

	return nil
}

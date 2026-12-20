package pgstorage

import (
	"context"
	"fmt"

	"museum/internal/models"

	"github.com/pkg/errors"
)

func (storage *PGstorage) GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error) {
	if len(itemIDs) == 0 {
		return []*models.MuseumItem{}, nil
	}

	intIDs := make([]int64, 0, len(itemIDs))
	for _, id := range itemIDs {
		intIDs = append(intIDs, int64(id))
	}

	query := fmt.Sprintf(`
		SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
		FROM %s
		WHERE %s = ANY($1)
	`, idColumnName, nameColumnName, storageIDColumnName, archivedColumnName,
		materialColumnName, dimensionsColumnName, weightColumnName, periodColumnName,
		conditionColumnName, additionalInfoColumnName, tableName, idColumnName)

	rows, err := storage.db.Query(ctx, query, intIDs)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения музейных предметов")
	}
	defer rows.Close()

	var result []*models.MuseumItem
	for rows.Next() {
		var item models.MuseumItem
		err := rows.Scan(&item.ID, &item.Name, &item.StorageID, &item.Archived,
			&item.Material, &item.Dimensions, &item.Weight, &item.Period,
			&item.Condition, &item.AdditionalInfo)
		if err != nil {
			return nil, errors.Wrap(err, "ошибка чтения строки предмета")
		}
		result = append(result, &item)
	}

	return result, nil
}

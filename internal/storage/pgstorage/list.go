package pgstorage

import (
	"context"
	"fmt"

	"museum/internal/models"

	"github.com/pkg/errors"
)

func (storage *PGstorage) ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error) {
	sql := fmt.Sprintf(`
		SELECT %s, %s, %s, %s, %s, %s, %s, %s, %s, %s
		FROM %s
		WHERE %s = $1
			AND ($2 = 0 OR %s = $2)
			AND ($3 = '' OR %s ILIKE '%%' || $3 || '%%')
		ORDER BY %s
	`, idColumnName, nameColumnName, storageIDColumnName, archivedColumnName,
		materialColumnName, dimensionsColumnName, weightColumnName, periodColumnName,
		conditionColumnName, additionalInfoColumnName, tableName, archivedColumnName,
		storageIDColumnName, nameColumnName, idColumnName)

	rows, err := storage.db.Query(ctx, sql, archived, int64(storageID), query)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка чтения списка музейных предметов")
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

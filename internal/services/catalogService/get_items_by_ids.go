package catalogService

import (
	"context"

	"museum/internal/models"
)

func (service *CatalogService) GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error) {
	if len(itemIDs) == 0 {
		return []*models.MuseumItem{}, nil
	}

	var result []*models.MuseumItem
	var missedIDs []uint64

	if service.itemCache != nil {
		for _, itemID := range itemIDs {
			cachedItem, found := service.itemCache.Get(ctx, itemID)
			if found {
				result = append(result, cachedItem)
			} else {
				missedIDs = append(missedIDs, itemID)
			}
		}
	} else {
		missedIDs = itemIDs
	}

	if len(missedIDs) == 0 {
		return result, nil
	}

	fromDB, err := service.itemStorage.GetItemsByIDs(ctx, missedIDs)
	if err != nil {
		return nil, err
	}

	for _, item := range fromDB {
		if service.itemCache != nil {
			_ = service.itemCache.Set(ctx, item)
		}
		result = append(result, item)
	}

	return result, nil
}

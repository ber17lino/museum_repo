package catalogService

import (
	"context"

	"museum/internal/models"
)

func (service *CatalogService) UpsertItems(ctx context.Context, items []*models.MuseumItem) error {
	err := service.validateItems(items)
	if err != nil {
		return err
	}

	err = service.itemStorage.UpsertItems(ctx, items)
	if err != nil {
		return err
	}

	if service.itemCache != nil {
		for _, item := range items {
			_ = service.itemCache.Delete(ctx, item.ID)
		}
	}

	return nil
}

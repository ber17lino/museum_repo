package catalogService

import (
	"context"

	"museum/internal/models"
)

func (service *CatalogService) ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error) {
	return service.itemStorage.ListItems(ctx, query, storageID, archived)
}

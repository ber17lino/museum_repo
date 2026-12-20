package catalog_service_api

import (
	"context"

	"museum/internal/models"
	"museum/internal/pb/catalog_api"
)

type catalogService interface {
	GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error)
	ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error)
	UpsertItems(ctx context.Context, items []*models.MuseumItem) error
	SetItemArchived(ctx context.Context, itemID uint64, archived bool) error
}

type CatalogServiceAPI struct {
	catalog_api.UnimplementedCatalogServiceServer
	catalogService catalogService
}

func NewCatalogServiceAPI(catalogService catalogService) *CatalogServiceAPI {
	return &CatalogServiceAPI{
		catalogService: catalogService,
	}
}

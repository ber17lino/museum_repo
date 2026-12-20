package catalogService

import (
	"context"

	"museum/internal/models"
)

type ItemStorage interface {
	GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error)
	ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error)
	UpsertItems(ctx context.Context, items []*models.MuseumItem) error
	UpdateItemStorage(ctx context.Context, itemID uint64, storageID uint64) error
	UpdateItemArchived(ctx context.Context, itemID uint64, archived bool) error
}

type ItemCache interface {
	Get(ctx context.Context, itemID uint64) (*models.MuseumItem, bool)
	Set(ctx context.Context, item *models.MuseumItem) error
	Delete(ctx context.Context, itemID uint64) error
}

type CatalogService struct {
	itemStorage ItemStorage
	itemCache   ItemCache
	minNameLen  int
	maxNameLen  int
}

func NewCatalogService(itemStorage ItemStorage, itemCache ItemCache, minNameLen int, maxNameLen int) *CatalogService {
	return &CatalogService{
		itemStorage: itemStorage,
		itemCache:   itemCache,
		minNameLen:  minNameLen,
		maxNameLen:  maxNameLen,
	}
}

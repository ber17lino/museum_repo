package locationprocessor

import "context"

type catalogService interface {
	SetItemStorage(ctx context.Context, itemID uint64, storageID uint64) error
}

type LocationProcessor struct {
	catalogService catalogService
}

func NewLocationProcessor(catalogService catalogService) *LocationProcessor {
	return &LocationProcessor{
		catalogService: catalogService,
	}
}

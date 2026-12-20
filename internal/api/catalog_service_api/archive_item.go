package catalog_service_api

import (
	"context"

	"museum/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) ArchiveItem(ctx context.Context, req *catalog_api.ArchiveItemRequest) (*catalog_api.ArchiveItemResponse, error) {
	err := api.catalogService.SetItemArchived(ctx, req.Id, true)
	if err != nil {
		return nil, err
	}

	return &catalog_api.ArchiveItemResponse{}, nil
}

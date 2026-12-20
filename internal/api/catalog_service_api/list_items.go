package catalog_service_api

import (
	"context"

	"museum/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) ListItems(ctx context.Context, req *catalog_api.ListItemsRequest) (*catalog_api.ListItemsResponse, error) {
	items, err := api.catalogService.ListItems(ctx, req.Query, req.StorageId, req.Archived)
	if err != nil {
		return nil, err
	}

	return &catalog_api.ListItemsResponse{
		Items: mapItemsToProto(items),
	}, nil
}

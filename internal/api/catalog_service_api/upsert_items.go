package catalog_service_api

import (
	"context"

	"museum/internal/models"
	"museum/internal/pb/catalog_api"
	protoModels "museum/internal/pb/models"
)

func (api *CatalogServiceAPI) UpsertItems(ctx context.Context, req *catalog_api.UpsertItemsRequest) (*catalog_api.UpsertItemsResponse, error) {
	err := api.catalogService.UpsertItems(ctx, mapUpsertToModels(req.Items))
	if err != nil {
		return nil, err
	}
	return &catalog_api.UpsertItemsResponse{}, nil
}

func mapUpsertToModels(items []*protoModels.MuseumItemUpsert) []*models.MuseumItem {
	result := make([]*models.MuseumItem, 0, len(items))
	for _, item := range items {
		result = append(result, &models.MuseumItem{
			ID:             item.Id,
			Name:           item.Name,
			StorageID:      item.StorageId,
			Archived:       item.Archived,
			Material:       item.Material,
			Dimensions:     item.Dimensions,
			Weight:         item.Weight,
			Period:         item.Period,
			Condition:      item.Condition,
			AdditionalInfo: item.AdditionalInfo,
		})
	}
	return result
}

package catalog_service_api

import (
	"context"

	"museum/internal/models"
	"museum/internal/pb/catalog_api"
	protoModels "museum/internal/pb/models"
)

func (api *CatalogServiceAPI) GetItemsByIDs(ctx context.Context, req *catalog_api.GetItemsByIDsRequest) (*catalog_api.GetItemsByIDsResponse, error) {
	items, err := api.catalogService.GetItemsByIDs(ctx, req.Ids)
	if err != nil {
		return nil, err
	}

	return &catalog_api.GetItemsByIDsResponse{
		Items: mapItemsToProto(items),
	}, nil
}

func mapItemsToProto(items []*models.MuseumItem) []*protoModels.MuseumItem {
	result := make([]*protoModels.MuseumItem, 0, len(items))
	for _, item := range items {
		result = append(result, &protoModels.MuseumItem{
			Id:             item.ID,
			Name:           item.Name,
			StorageId:      item.StorageID,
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

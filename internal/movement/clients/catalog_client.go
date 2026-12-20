package clients

import (
	"context"

	"museum/internal/models"
	"museum/internal/pb/catalog_api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type CatalogClient struct {
	client catalog_api.CatalogServiceClient
}

func NewCatalogClient(addr string) (*CatalogClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &CatalogClient{
		client: catalog_api.NewCatalogServiceClient(conn),
	}, nil
}

func (catalog *CatalogClient) GetItemByID(ctx context.Context, itemID uint64) (*models.MuseumItem, error) {
	resp, err := catalog.client.GetItemsByIDs(ctx, &catalog_api.GetItemsByIDsRequest{
		Ids: []uint64{itemID},
	})
	if err != nil {
		return nil, err
	}

	if len(resp.Items) == 0 {
		return nil, nil
	}

	item := resp.Items[0]
	return &models.MuseumItem{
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
	}, nil
}

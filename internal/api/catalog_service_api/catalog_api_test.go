package catalog_service_api

import (
	"context"
	"errors"
	"testing"

	"museum/internal/models"
	"museum/internal/pb/catalog_api"
	protoModels "museum/internal/pb/models"
)

type fakeCatalogService struct {
	items []*models.MuseumItem
	err   error
}

func (service *fakeCatalogService) GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.items, nil
}

func (service *fakeCatalogService) ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.items, nil
}

func (service *fakeCatalogService) UpsertItems(ctx context.Context, items []*models.MuseumItem) error {
	if service.err != nil {
		return service.err
	}
	service.items = items
	return nil
}

func (service *fakeCatalogService) SetItemArchived(ctx context.Context, itemID uint64, archived bool) error {
	return service.err
}

func TestCatalogServiceAPI(t *testing.T) {
	service := &fakeCatalogService{}
	api := NewCatalogServiceAPI(service)

	_, err := api.UpsertItems(context.Background(), &catalog_api.UpsertItemsRequest{
		Items: []*protoModels.MuseumItemUpsert{
			{Id: 1, Name: "Амфора", StorageId: 2, Material: "глина"},
		},
	})
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}

	resp, err := api.GetItemsByIDs(context.Background(), &catalog_api.GetItemsByIDsRequest{
		Ids: []uint64{1},
	})
	if err != nil || len(resp.Items) != 1 {
		t.Fatalf("ожидался 1 предмет")
	}

	listResp, err := api.ListItems(context.Background(), &catalog_api.ListItemsRequest{Query: "амфора"})
	if err != nil || len(listResp.Items) != 1 {
		t.Fatalf("ожидался 1 предмет в списке")
	}

	_, err = api.ArchiveItem(context.Background(), &catalog_api.ArchiveItemRequest{Id: 1})
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}

	service.err = errors.New("error")
	if _, err := api.UpsertItems(context.Background(), &catalog_api.UpsertItemsRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка UpsertItems")
	}
	if _, err := api.GetItemsByIDs(context.Background(), &catalog_api.GetItemsByIDsRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка GetItemsByIDs")
	}
	if _, err := api.ListItems(context.Background(), &catalog_api.ListItemsRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка ListItems")
	}
	if _, err := api.ArchiveItem(context.Background(), &catalog_api.ArchiveItemRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка ArchiveItem")
	}
}

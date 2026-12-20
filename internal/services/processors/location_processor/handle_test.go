package locationprocessor

import (
	"context"
	"errors"
	"testing"

	"museum/internal/models"
)

type fakeService struct {
	lastID        uint64
	lastStorageID uint64
	err           error
}

func (service *fakeService) SetItemStorage(ctx context.Context, itemID uint64, storageID uint64) error {
	if service.err != nil {
		return service.err
	}
	service.lastID = itemID
	service.lastStorageID = storageID
	return nil
}

func TestHandle(t *testing.T) {
	service := &fakeService{}
	processor := NewLocationProcessor(service)

	err := processor.Handle(context.Background(), &models.LocationEvent{
		ItemID:    5,
		StorageID: 3,
	})
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}
	if service.lastID != 5 || service.lastStorageID != 3 {
		t.Fatalf("событие обработано неверно")
	}

	service.err = errors.New("service error")
	err = processor.Handle(context.Background(), &models.LocationEvent{ItemID: 5, StorageID: 4})
	if err == nil {
		t.Fatalf("ожидалась ошибка")
	}
}

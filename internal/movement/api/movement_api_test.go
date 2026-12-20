package api

import (
	"context"
	"errors"
	"testing"

	"museum/internal/movement/models"
	"museum/internal/pb/movement_api"
)

type fakeMovementService struct {
	movement  *models.Movement
	movements []*models.Movement
	storage   *models.Storage
	storages  []*models.Storage
	err       error
}

func (service *fakeMovementService) CreateStorage(ctx context.Context, name string, description string) (*models.Storage, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.storage, nil
}

func (service *fakeMovementService) UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*models.Storage, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.storage, nil
}

func (service *fakeMovementService) GetStorages(ctx context.Context) ([]*models.Storage, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.storages, nil
}

func (service *fakeMovementService) CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*models.Movement, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.movement, nil
}

func (service *fakeMovementService) GetMovementsByItem(ctx context.Context, itemID uint64) ([]*models.Movement, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.movements, nil
}

func (service *fakeMovementService) GetMovements(ctx context.Context) ([]*models.Movement, error) {
	if service.err != nil {
		return nil, service.err
	}
	return service.movements, nil
}

func TestMovementServiceAPI(t *testing.T) {
	storageSample := &models.Storage{ID: 1, Name: "Основное хранилище"}
	movementSample := &models.Movement{ID: 1, ItemID: 10, FromStorageID: 1, ToStorageID: 2, MovedAt: "2024-05-01", Reason: "выставка"}
	service := &fakeMovementService{
		storage:   storageSample,
		storages:  []*models.Storage{storageSample},
		movement:  movementSample,
		movements: []*models.Movement{movementSample},
	}
	api := NewMovementServiceAPI(service)

	createStorageResp, err := api.CreateStorage(context.Background(), &movement_api.CreateStorageRequest{Name: "Основное хранилище"})
	if err != nil || createStorageResp.Storage.Id != 1 {
		t.Fatalf("ожидался успешный CreateStorage")
	}

	updateStorageResp, err := api.UpdateStorage(context.Background(), &movement_api.UpdateStorageRequest{Id: 1, Name: "Основное хранилище"})
	if err != nil || updateStorageResp.Storage.Id != 1 {
		t.Fatalf("ожидался успешный UpdateStorage")
	}

	storagesResp, err := api.GetStorages(context.Background(), &movement_api.GetStoragesRequest{})
	if err != nil || len(storagesResp.Storages) != 1 {
		t.Fatalf("ожидалось 1 место хранения")
	}

	createMovementResp, err := api.CreateMovement(context.Background(), &movement_api.CreateMovementRequest{ItemId: 10, FromStorageId: 1, ToStorageId: 2})
	if err != nil || createMovementResp.Movement.Id != 1 {
		t.Fatalf("ожидался успешный CreateMovement")
	}

	byItemResp, err := api.GetMovementsByItem(context.Background(), &movement_api.GetMovementsByItemRequest{ItemId: 10})
	if err != nil || len(byItemResp.Movements) != 1 {
		t.Fatalf("ожидалось 1 перемещение по предмету")
	}

	listResp, err := api.GetMovements(context.Background(), &movement_api.GetMovementsRequest{})
	if err != nil || len(listResp.Movements) != 1 {
		t.Fatalf("ожидалось 1 перемещение")
	}

	service.err = errors.New("error")
	if _, err := api.CreateStorage(context.Background(), &movement_api.CreateStorageRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка CreateStorage")
	}
	if _, err := api.UpdateStorage(context.Background(), &movement_api.UpdateStorageRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка UpdateStorage")
	}
	if _, err := api.GetStorages(context.Background(), &movement_api.GetStoragesRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка GetStorages")
	}
	if _, err := api.CreateMovement(context.Background(), &movement_api.CreateMovementRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка CreateMovement")
	}
	if _, err := api.GetMovementsByItem(context.Background(), &movement_api.GetMovementsByItemRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка GetMovementsByItem")
	}
	if _, err := api.GetMovements(context.Background(), &movement_api.GetMovementsRequest{}); err == nil {
		t.Fatalf("ожидалась ошибка GetMovements")
	}
}

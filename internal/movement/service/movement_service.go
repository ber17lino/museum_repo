package service

import (
	"context"
	"errors"

	"museum/internal/models"
	movementModels "museum/internal/movement/models"
)

type MovementStorage interface {
	CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*movementModels.Movement, error)
	GetMovementsByItem(ctx context.Context, itemID uint64) ([]*movementModels.Movement, error)
	GetAllMovements(ctx context.Context) ([]*movementModels.Movement, error)
}

type StorageStorage interface {
	CreateStorage(ctx context.Context, name string, description string) (*movementModels.Storage, error)
	UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*movementModels.Storage, error)
	GetStorageByID(ctx context.Context, storageID uint64) (*movementModels.Storage, error)
	GetStorages(ctx context.Context) ([]*movementModels.Storage, error)
}

type CatalogChecker interface {
	GetItemByID(ctx context.Context, itemID uint64) (*models.MuseumItem, error)
}

type EventSender interface {
	SendLocationChanged(ctx context.Context, itemID uint64, storageID uint64) error
}

type MovementService struct {
	storage  MovementStorage
	storages StorageStorage
	catalog  CatalogChecker
	producer EventSender
}

func NewMovementService(storage MovementStorage, storages StorageStorage, catalog CatalogChecker, producer EventSender) *MovementService {
	return &MovementService{
		storage:  storage,
		storages: storages,
		catalog:  catalog,
		producer: producer,
	}
}

func (service *MovementService) CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*movementModels.Movement, error) {
	if itemID == 0 {
		return nil, errors.New("id предмета должен быть больше 0")
	}
	if fromStorageID == 0 {
		return nil, errors.New("id исходного места хранения должен быть больше 0")
	}
	if toStorageID == 0 {
		return nil, errors.New("id нового места хранения должен быть больше 0")
	}
	if fromStorageID == toStorageID {
		return nil, errors.New("исходное и новое место хранения совпадают")
	}
	if movedAt == "" {
		return nil, errors.New("дата перемещения не должна быть пустой")
	}
	if reason == "" {
		return nil, errors.New("причина перемещения не должна быть пустой")
	}

	item, err := service.catalog.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, errors.New("музейный предмет не найден")
	}

	_, err = service.storages.GetStorageByID(ctx, fromStorageID)
	if err != nil {
		return nil, err
	}

	_, err = service.storages.GetStorageByID(ctx, toStorageID)
	if err != nil {
		return nil, err
	}

	movement, err := service.storage.CreateMovement(ctx, itemID, fromStorageID, toStorageID, movedAt, reason)
	if err != nil {
		return nil, err
	}

	err = service.producer.SendLocationChanged(ctx, itemID, toStorageID)
	if err != nil {
		return nil, err
	}

	return movement, nil
}

func (service *MovementService) GetMovementsByItem(ctx context.Context, itemID uint64) ([]*movementModels.Movement, error) {
	if itemID == 0 {
		return nil, errors.New("id предмета должен быть больше 0")
	}

	return service.storage.GetMovementsByItem(ctx, itemID)
}

func (service *MovementService) GetMovements(ctx context.Context) ([]*movementModels.Movement, error) {
	return service.storage.GetAllMovements(ctx)
}

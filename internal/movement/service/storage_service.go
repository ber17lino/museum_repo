package service

import (
	"context"
	"errors"

	movementModels "museum/internal/movement/models"
)

func (service *MovementService) CreateStorage(ctx context.Context, name string, description string) (*movementModels.Storage, error) {
	if name == "" {
		return nil, errors.New("название места хранения не должно быть пустым")
	}

	return service.storages.CreateStorage(ctx, name, description)
}

func (service *MovementService) UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*movementModels.Storage, error) {
	if storageID == 0 {
		return nil, errors.New("id места хранения должен быть больше 0")
	}
	if name == "" {
		return nil, errors.New("название места хранения не должно быть пустым")
	}

	return service.storages.UpdateStorage(ctx, storageID, name, description)
}

func (service *MovementService) GetStorages(ctx context.Context) ([]*movementModels.Storage, error) {
	return service.storages.GetStorages(ctx)
}

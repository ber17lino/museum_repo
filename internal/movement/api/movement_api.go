package api

import (
	"context"

	"museum/internal/movement/models"
	"museum/internal/pb/movement_api"
)

type movementService interface {
	CreateStorage(ctx context.Context, name string, description string) (*models.Storage, error)
	UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*models.Storage, error)
	GetStorages(ctx context.Context) ([]*models.Storage, error)
	CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*models.Movement, error)
	GetMovementsByItem(ctx context.Context, itemID uint64) ([]*models.Movement, error)
	GetMovements(ctx context.Context) ([]*models.Movement, error)
}

type MovementServiceAPI struct {
	movement_api.UnimplementedMovementServiceServer
	service movementService
}

func NewMovementServiceAPI(service movementService) *MovementServiceAPI {
	return &MovementServiceAPI{
		service: service,
	}
}

func (api *MovementServiceAPI) CreateStorage(ctx context.Context, req *movement_api.CreateStorageRequest) (*movement_api.CreateStorageResponse, error) {
	storage, err := api.service.CreateStorage(ctx, req.Name, req.Description)
	if err != nil {
		return nil, err
	}

	return &movement_api.CreateStorageResponse{
		Storage: mapStorageToProto(storage),
	}, nil
}

func (api *MovementServiceAPI) UpdateStorage(ctx context.Context, req *movement_api.UpdateStorageRequest) (*movement_api.UpdateStorageResponse, error) {
	storage, err := api.service.UpdateStorage(ctx, req.Id, req.Name, req.Description)
	if err != nil {
		return nil, err
	}

	return &movement_api.UpdateStorageResponse{
		Storage: mapStorageToProto(storage),
	}, nil
}

func (api *MovementServiceAPI) GetStorages(ctx context.Context, req *movement_api.GetStoragesRequest) (*movement_api.GetStoragesResponse, error) {
	storages, err := api.service.GetStorages(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*movement_api.StorageInfo, 0, len(storages))
	for _, storage := range storages {
		result = append(result, mapStorageToProto(storage))
	}

	return &movement_api.GetStoragesResponse{
		Storages: result,
	}, nil
}

func (api *MovementServiceAPI) CreateMovement(ctx context.Context, req *movement_api.CreateMovementRequest) (*movement_api.CreateMovementResponse, error) {
	movement, err := api.service.CreateMovement(ctx, req.ItemId, req.FromStorageId, req.ToStorageId, req.MovedAt, req.Reason)
	if err != nil {
		return nil, err
	}

	return &movement_api.CreateMovementResponse{
		Movement: mapMovementToProto(movement),
	}, nil
}

func (api *MovementServiceAPI) GetMovementsByItem(ctx context.Context, req *movement_api.GetMovementsByItemRequest) (*movement_api.GetMovementsByItemResponse, error) {
	movements, err := api.service.GetMovementsByItem(ctx, req.ItemId)
	if err != nil {
		return nil, err
	}

	result := make([]*movement_api.MovementInfo, 0, len(movements))
	for _, movement := range movements {
		result = append(result, mapMovementToProto(movement))
	}

	return &movement_api.GetMovementsByItemResponse{
		Movements: result,
	}, nil
}

func (api *MovementServiceAPI) GetMovements(ctx context.Context, req *movement_api.GetMovementsRequest) (*movement_api.GetMovementsResponse, error) {
	movements, err := api.service.GetMovements(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*movement_api.MovementInfo, 0, len(movements))
	for _, movement := range movements {
		result = append(result, mapMovementToProto(movement))
	}

	return &movement_api.GetMovementsResponse{
		Movements: result,
	}, nil
}

func mapStorageToProto(storage *models.Storage) *movement_api.StorageInfo {
	return &movement_api.StorageInfo{
		Id:          storage.ID,
		Name:        storage.Name,
		Description: storage.Description,
	}
}

func mapMovementToProto(movement *models.Movement) *movement_api.MovementInfo {
	return &movement_api.MovementInfo{
		Id:            movement.ID,
		ItemId:        movement.ItemID,
		FromStorageId: movement.FromStorageID,
		ToStorageId:   movement.ToStorageID,
		MovedAt:       movement.MovedAt,
		Reason:        movement.Reason,
	}
}

package service

import (
	"context"
	"errors"
	"testing"

	"museum/internal/models"
	movementModels "museum/internal/movement/models"
)

type fakeMovementStorage struct {
	movements map[uint64]*movementModels.Movement
	nextID    uint64
	createErr error
	getErr    error
	listErr   error
}

func newFakeMovementStorage() *fakeMovementStorage {
	return &fakeMovementStorage{
		movements: make(map[uint64]*movementModels.Movement),
		nextID:    1,
	}
}

func (storage *fakeMovementStorage) CreateMovement(ctx context.Context, itemID uint64, fromStorageID uint64, toStorageID uint64, movedAt string, reason string) (*movementModels.Movement, error) {
	if storage.createErr != nil {
		return nil, storage.createErr
	}
	movement := &movementModels.Movement{
		ID:            storage.nextID,
		ItemID:        itemID,
		FromStorageID: fromStorageID,
		ToStorageID:   toStorageID,
		MovedAt:       movedAt,
		Reason:        reason,
	}
	storage.movements[storage.nextID] = movement
	storage.nextID++
	return movement, nil
}

func (storage *fakeMovementStorage) GetMovementsByItem(ctx context.Context, itemID uint64) ([]*movementModels.Movement, error) {
	if storage.getErr != nil {
		return nil, storage.getErr
	}
	var result []*movementModels.Movement
	for _, movement := range storage.movements {
		if movement.ItemID == itemID {
			result = append(result, movement)
		}
	}
	return result, nil
}

func (storage *fakeMovementStorage) GetAllMovements(ctx context.Context) ([]*movementModels.Movement, error) {
	if storage.listErr != nil {
		return nil, storage.listErr
	}
	var result []*movementModels.Movement
	for _, movement := range storage.movements {
		result = append(result, movement)
	}
	return result, nil
}

type fakeStorageStorage struct {
	storages  map[uint64]*movementModels.Storage
	nextID    uint64
	createErr error
	updateErr error
	getErr    error
	listErr   error
}

func newFakeStorageStorage() *fakeStorageStorage {
	return &fakeStorageStorage{
		storages: make(map[uint64]*movementModels.Storage),
		nextID:   1,
	}
}

func (storage *fakeStorageStorage) CreateStorage(ctx context.Context, name string, description string) (*movementModels.Storage, error) {
	if storage.createErr != nil {
		return nil, storage.createErr
	}
	storageInfo := &movementModels.Storage{ID: storage.nextID, Name: name, Description: description}
	storage.storages[storage.nextID] = storageInfo
	storage.nextID++
	return storageInfo, nil
}

func (storage *fakeStorageStorage) UpdateStorage(ctx context.Context, storageID uint64, name string, description string) (*movementModels.Storage, error) {
	if storage.updateErr != nil {
		return nil, storage.updateErr
	}
	storageInfo, ok := storage.storages[storageID]
	if !ok {
		return nil, errors.New("место хранения не найдено")
	}
	storageInfo.Name = name
	storageInfo.Description = description
	return storageInfo, nil
}

func (storage *fakeStorageStorage) GetStorageByID(ctx context.Context, storageID uint64) (*movementModels.Storage, error) {
	if storage.getErr != nil {
		return nil, storage.getErr
	}
	storageInfo, ok := storage.storages[storageID]
	if !ok {
		return nil, errors.New("место хранения не найдено")
	}
	return storageInfo, nil
}

func (storage *fakeStorageStorage) GetStorages(ctx context.Context) ([]*movementModels.Storage, error) {
	if storage.listErr != nil {
		return nil, storage.listErr
	}
	var result []*movementModels.Storage
	for _, storageInfo := range storage.storages {
		result = append(result, storageInfo)
	}
	return result, nil
}

type fakeCatalogChecker struct {
	item *models.MuseumItem
	err  error
}

func (checker *fakeCatalogChecker) GetItemByID(ctx context.Context, itemID uint64) (*models.MuseumItem, error) {
	if checker.err != nil {
		return nil, checker.err
	}
	return checker.item, nil
}

type fakeEventSender struct {
	lastItemID    uint64
	lastStorageID uint64
	err           error
}

func (sender *fakeEventSender) SendLocationChanged(ctx context.Context, itemID uint64, storageID uint64) error {
	if sender.err != nil {
		return sender.err
	}
	sender.lastItemID = itemID
	sender.lastStorageID = storageID
	return nil
}

func newServiceWithStorages() (*MovementService, *fakeMovementStorage, *fakeStorageStorage, *fakeCatalogChecker, *fakeEventSender) {
	movementStorage := newFakeMovementStorage()
	storageStorage := newFakeStorageStorage()
	storageStorage.storages[1] = &movementModels.Storage{ID: 1, Name: "Основное хранилище"}
	storageStorage.storages[2] = &movementModels.Storage{ID: 2, Name: "Выставочный зал № 1"}
	storageStorage.nextID = 3
	catalog := &fakeCatalogChecker{item: &models.MuseumItem{ID: 10, Name: "Амфора"}}
	producer := &fakeEventSender{}
	service := NewMovementService(movementStorage, storageStorage, catalog, producer)
	return service, movementStorage, storageStorage, catalog, producer
}

func TestCreateMovementSuccess(t *testing.T) {
	service, _, _, _, producer := newServiceWithStorages()

	movement, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", "выставка")
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}
	if movement.ToStorageID != 2 {
		t.Fatalf("ожидалось новое место хранения 2")
	}
	if producer.lastItemID != 10 || producer.lastStorageID != 2 {
		t.Fatalf("ожидалось событие kafka (itemID=10, storageID=2)")
	}
}

func TestCreateMovementErrors(t *testing.T) {
	service, movementStorage, _, catalog, producer := newServiceWithStorages()

	if _, err := service.CreateMovement(context.Background(), 0, 1, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка для itemID = 0")
	}
	if _, err := service.CreateMovement(context.Background(), 10, 0, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка для fromStorageID = 0")
	}
	if _, err := service.CreateMovement(context.Background(), 10, 1, 0, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка для toStorageID = 0")
	}
	if _, err := service.CreateMovement(context.Background(), 10, 1, 1, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка для совпадающих мест")
	}
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка для пустой даты")
	}
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", ""); err == nil {
		t.Fatalf("ожидалась ошибка для пустой причины")
	}

	catalog.err = errors.New("grpc error")
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка grpc")
	}

	catalog.err = nil
	catalog.item = nil
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка что предмет не найден")
	}

	catalog.item = &models.MuseumItem{ID: 10, Name: "Амфора"}
	if _, err := service.CreateMovement(context.Background(), 10, 99, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка что исходное место не найдено")
	}

	movementStorage.createErr = errors.New("db error")
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка бд")
	}

	movementStorage.createErr = nil
	producer.err = errors.New("kafka error")
	if _, err := service.CreateMovement(context.Background(), 10, 1, 2, "2024-05-01", "выставка"); err == nil {
		t.Fatalf("ожидалась ошибка kafka")
	}
}

func TestGetMovements(t *testing.T) {
	service, movementStorage, _, _, _ := newServiceWithStorages()
	movementStorage.movements[1] = &movementModels.Movement{ID: 1, ItemID: 10, FromStorageID: 1, ToStorageID: 2, MovedAt: "2024-05-01", Reason: "выставка"}

	if _, err := service.GetMovementsByItem(context.Background(), 0); err == nil {
		t.Fatalf("ожидалась ошибка для itemID = 0")
	}

	byItem, err := service.GetMovementsByItem(context.Background(), 10)
	if err != nil || len(byItem) != 1 {
		t.Fatalf("ожидалось 1 перемещение")
	}

	all, err := service.GetMovements(context.Background())
	if err != nil || len(all) != 1 {
		t.Fatalf("ожидалось 1 перемещение в общем списке")
	}
}

func TestStorageOperations(t *testing.T) {
	service, _, storageStorage, _, _ := newServiceWithStorages()

	if _, err := service.CreateStorage(context.Background(), "", ""); err == nil {
		t.Fatalf("ожидалась ошибка для пустого названия")
	}

	storageInfo, err := service.CreateStorage(context.Background(), "Реставрационная мастерская", "мастерская")
	if err != nil || storageInfo.Name != "Реставрационная мастерская" {
		t.Fatalf("ожидалось создание места хранения")
	}

	if _, err := service.UpdateStorage(context.Background(), 0, "Имя", ""); err == nil {
		t.Fatalf("ожидалась ошибка для storageID = 0")
	}
	if _, err := service.UpdateStorage(context.Background(), 1, "", ""); err == nil {
		t.Fatalf("ожидалась ошибка для пустого названия")
	}

	updated, err := service.UpdateStorage(context.Background(), 1, "Основное хранилище", "обновлено")
	if err != nil || updated.Name != "Основное хранилище" {
		t.Fatalf("ожидалось обновление места хранения")
	}

	storages, err := service.GetStorages(context.Background())
	if err != nil || len(storages) != 3 {
		t.Fatalf("ожидалось 3 места хранения, получили %d", len(storages))
	}

	storageStorage.listErr = errors.New("db error")
	if _, err := service.GetStorages(context.Background()); err == nil {
		t.Fatalf("ожидалась ошибка бд")
	}
}

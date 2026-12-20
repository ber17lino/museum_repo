package catalogService

import (
	"context"
	"errors"
	"testing"

	"museum/internal/models"
)

type fakeItemStorage struct {
	items     map[uint64]*models.MuseumItem
	upsertErr error
	getErr    error
	updateErr error
	getCalls  int
}

func newFakeItemStorage() *fakeItemStorage {
	return &fakeItemStorage{
		items: make(map[uint64]*models.MuseumItem),
	}
}

func (storage *fakeItemStorage) GetItemsByIDs(ctx context.Context, itemIDs []uint64) ([]*models.MuseumItem, error) {
	storage.getCalls++
	if storage.getErr != nil {
		return nil, storage.getErr
	}
	var result []*models.MuseumItem
	for _, id := range itemIDs {
		if item, ok := storage.items[id]; ok {
			result = append(result, item)
		}
	}
	return result, nil
}

func (storage *fakeItemStorage) ListItems(ctx context.Context, query string, storageID uint64, archived bool) ([]*models.MuseumItem, error) {
	if storage.getErr != nil {
		return nil, storage.getErr
	}
	var result []*models.MuseumItem
	for _, item := range storage.items {
		result = append(result, item)
	}
	return result, nil
}

func (storage *fakeItemStorage) UpsertItems(ctx context.Context, items []*models.MuseumItem) error {
	if storage.upsertErr != nil {
		return storage.upsertErr
	}
	for _, item := range items {
		storage.items[item.ID] = item
	}
	return nil
}

func (storage *fakeItemStorage) UpdateItemStorage(ctx context.Context, itemID uint64, storageID uint64) error {
	if storage.updateErr != nil {
		return storage.updateErr
	}
	if item, ok := storage.items[itemID]; ok {
		item.StorageID = storageID
	}
	return nil
}

func (storage *fakeItemStorage) UpdateItemArchived(ctx context.Context, itemID uint64, archived bool) error {
	if storage.updateErr != nil {
		return storage.updateErr
	}
	if item, ok := storage.items[itemID]; ok {
		item.Archived = archived
	}
	return nil
}

type fakeItemCache struct {
	data map[uint64]*models.MuseumItem
}

func newFakeItemCache() *fakeItemCache {
	return &fakeItemCache{
		data: make(map[uint64]*models.MuseumItem),
	}
}

func (cache *fakeItemCache) Get(ctx context.Context, itemID uint64) (*models.MuseumItem, bool) {
	item, ok := cache.data[itemID]
	return item, ok
}

func (cache *fakeItemCache) Set(ctx context.Context, item *models.MuseumItem) error {
	cache.data[item.ID] = item
	return nil
}

func (cache *fakeItemCache) Delete(ctx context.Context, itemID uint64) error {
	delete(cache.data, itemID)
	return nil
}

func TestUpsertItemsSuccess(t *testing.T) {
	storage := newFakeItemStorage()
	cache := newFakeItemCache()
	cache.data[1] = &models.MuseumItem{ID: 1, Name: "Старый экспонат", StorageID: 1}
	service := NewCatalogService(storage, cache, 1, 200)

	items := []*models.MuseumItem{
		{ID: 1, Name: "Древняя амфора", StorageID: 2, Material: "глина"},
	}

	err := service.UpsertItems(context.Background(), items)
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}
	if _, exists := cache.data[1]; exists {
		t.Fatalf("кэш должен был очиститься после обновления")
	}
}

func TestUpsertItemsValidationErrors(t *testing.T) {
	storage := newFakeItemStorage()
	service := NewCatalogService(storage, nil, 1, 10)

	cases := [][]*models.MuseumItem{
		{},
		{{ID: 0, Name: "Амфора", StorageID: 1}},
		{{ID: 1, Name: "", StorageID: 1}},
		{{ID: 1, Name: "Очень длинное название музейного предмета", StorageID: 1}},
	}

	for _, items := range cases {
		err := service.UpsertItems(context.Background(), items)
		if err == nil {
			t.Fatalf("ожидалась ошибка валидации для %+v", items)
		}
	}
}

func TestUpsertItemsStorageError(t *testing.T) {
	storage := newFakeItemStorage()
	storage.upsertErr = errors.New("db error")
	service := NewCatalogService(storage, nil, 1, 200)

	err := service.UpsertItems(context.Background(), []*models.MuseumItem{
		{ID: 1, Name: "Икона", StorageID: 1},
	})
	if err == nil {
		t.Fatalf("ожидалась ошибка бд")
	}
}

func TestGetItemsByIDsWithCache(t *testing.T) {
	storage := newFakeItemStorage()
	storage.items[1] = &models.MuseumItem{ID: 1, Name: "Амфора", StorageID: 1}
	storage.items[2] = &models.MuseumItem{ID: 2, Name: "Скульптура", StorageID: 2}
	cache := newFakeItemCache()
	service := NewCatalogService(storage, cache, 1, 200)

	emptyResult, err := service.GetItemsByIDs(context.Background(), []uint64{})
	if err != nil || len(emptyResult) != 0 {
		t.Fatalf("ожидался пустой список")
	}

	items, err := service.GetItemsByIDs(context.Background(), []uint64{1, 2})
	if err != nil || len(items) != 2 {
		t.Fatalf("ожидалось 2 предмета, получили %d, err: %v", len(items), err)
	}
	if storage.getCalls != 1 {
		t.Fatalf("ожидался 1 запрос в бд, было %d", storage.getCalls)
	}

	itemsFromCache, err := service.GetItemsByIDs(context.Background(), []uint64{1, 2})
	if err != nil || len(itemsFromCache) != 2 {
		t.Fatalf("ожидалось 2 предмета из кэша")
	}
	if storage.getCalls != 1 {
		t.Fatalf("повторный запрос должен был взять данные из кэша")
	}
}

func TestGetItemsByIDsWithoutCacheAndError(t *testing.T) {
	storage := newFakeItemStorage()
	storage.getErr = errors.New("db error")
	service := NewCatalogService(storage, nil, 1, 200)

	_, err := service.GetItemsByIDs(context.Background(), []uint64{1})
	if err == nil {
		t.Fatalf("ожидалась ошибка бд")
	}
}

func TestSetItemStorage(t *testing.T) {
	storage := newFakeItemStorage()
	storage.items[1] = &models.MuseumItem{ID: 1, Name: "Амфора", StorageID: 1}
	cache := newFakeItemCache()
	cache.data[1] = storage.items[1]
	service := NewCatalogService(storage, cache, 1, 200)

	err := service.SetItemStorage(context.Background(), 0, 2)
	if err == nil {
		t.Fatalf("ожидалась ошибка для id = 0")
	}

	err = service.SetItemStorage(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}
	if storage.items[1].StorageID != 2 {
		t.Fatalf("ожидалось storage_id = 2")
	}
	if _, exists := cache.data[1]; exists {
		t.Fatalf("кэш должен был очиститься")
	}

	storage.updateErr = errors.New("db error")
	err = service.SetItemStorage(context.Background(), 1, 3)
	if err == nil {
		t.Fatalf("ожидалась ошибка бд")
	}
}

func TestSetItemArchived(t *testing.T) {
	storage := newFakeItemStorage()
	storage.items[1] = &models.MuseumItem{ID: 1, Name: "Амфора", StorageID: 1}
	cache := newFakeItemCache()
	cache.data[1] = storage.items[1]
	service := NewCatalogService(storage, cache, 1, 200)

	err := service.SetItemArchived(context.Background(), 0, true)
	if err == nil {
		t.Fatalf("ожидалась ошибка для id = 0")
	}

	err = service.SetItemArchived(context.Background(), 1, true)
	if err != nil {
		t.Fatalf("ожидалась nil ошибка, получили: %v", err)
	}
	if !storage.items[1].Archived {
		t.Fatalf("ожидалось archived = true")
	}
	if _, exists := cache.data[1]; exists {
		t.Fatalf("кэш должен был очиститься")
	}
}

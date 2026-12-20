package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"museum/internal/models"

	"github.com/redis/go-redis/v9"
)

type CatalogCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewCatalogCache(addr string, ttl time.Duration) *CatalogCache {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &CatalogCache{
		client: client,
		ttl:    ttl,
	}
}

func (cache *CatalogCache) makeKey(itemID uint64) string {
	return fmt.Sprintf("passport:%d", itemID)
}

func (cache *CatalogCache) Get(ctx context.Context, itemID uint64) (*models.MuseumItem, bool) {
	data, err := cache.client.Get(ctx, cache.makeKey(itemID)).Result()
	if err != nil {
		return nil, false
	}

	var item models.MuseumItem
	err = json.Unmarshal([]byte(data), &item)
	if err != nil {
		return nil, false
	}

	return &item, true
}

func (cache *CatalogCache) Set(ctx context.Context, item *models.MuseumItem) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}

	return cache.client.Set(ctx, cache.makeKey(item.ID), data, cache.ttl).Err()
}

func (cache *CatalogCache) Delete(ctx context.Context, itemID uint64) error {
	return cache.client.Del(ctx, cache.makeKey(itemID)).Err()
}

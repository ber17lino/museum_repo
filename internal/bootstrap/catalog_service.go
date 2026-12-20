package bootstrap

import (
	"museum/config"
	"museum/internal/services/catalogService"
	"museum/internal/storage/pgstorage"
	"museum/internal/storage/rediscache"
)

func InitCatalogService(storage *pgstorage.PGstorage, cache *rediscache.CatalogCache, cfg *config.Config) *catalogService.CatalogService {
	return catalogService.NewCatalogService(
		storage,
		cache,
		cfg.CatalogSettings.MinNameLen,
		cfg.CatalogSettings.MaxNameLen,
	)
}

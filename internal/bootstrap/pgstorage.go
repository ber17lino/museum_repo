package bootstrap

import (
	"fmt"
	"log"
	"time"

	"museum/config"
	"museum/internal/storage/pgstorage"
	"museum/internal/storage/rediscache"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.CatalogDatabase.Username, cfg.CatalogDatabase.Password,
		cfg.CatalogDatabase.Host, cfg.CatalogDatabase.Port,
		cfg.CatalogDatabase.DBName, cfg.CatalogDatabase.SSLMode)

	storage, err := pgstorage.NewPGStorage(connString)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации бд: %v", err))
	}

	return storage
}

func InitRedisCache(cfg *config.Config) *rediscache.CatalogCache {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	return rediscache.NewCatalogCache(addr, 5*time.Minute)
}

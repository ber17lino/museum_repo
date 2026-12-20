package main

import (
	"fmt"
	"os"

	"museum/config"
	"museum/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига: %v", err))
	}

	itemStorage := bootstrap.InitPGStorage(cfg)
	itemCache := bootstrap.InitRedisCache(cfg)
	catalogService := bootstrap.InitCatalogService(itemStorage, itemCache, cfg)
	locationProcessor := bootstrap.InitLocationProcessor(catalogService)
	locationConsumer := bootstrap.InitLocationConsumer(cfg, locationProcessor)
	catalogAPI := bootstrap.InitCatalogServiceAPI(catalogService)

	bootstrap.AppRun(*catalogAPI, locationConsumer)
}

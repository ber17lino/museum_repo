package bootstrap

import (
	server "museum/internal/api/catalog_service_api"
	"museum/internal/services/catalogService"
)

func InitCatalogServiceAPI(catalogService *catalogService.CatalogService) *server.CatalogServiceAPI {
	return server.NewCatalogServiceAPI(catalogService)
}

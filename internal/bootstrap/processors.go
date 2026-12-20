package bootstrap

import (
	"museum/internal/services/catalogService"
	locationprocessor "museum/internal/services/processors/location_processor"
)

func InitLocationProcessor(catalogService *catalogService.CatalogService) *locationprocessor.LocationProcessor {
	return locationprocessor.NewLocationProcessor(catalogService)
}

package locationprocessor

import (
	"context"

	"museum/internal/models"
)

func (processor *LocationProcessor) Handle(ctx context.Context, event *models.LocationEvent) error {
	return processor.catalogService.SetItemStorage(ctx, event.ItemID, event.StorageID)
}

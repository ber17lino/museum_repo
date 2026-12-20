package catalogService

import (
	"context"
	"errors"
)

func (service *CatalogService) SetItemArchived(ctx context.Context, itemID uint64, archived bool) error {
	if itemID == 0 {
		return errors.New("id предмета должен быть больше 0")
	}

	err := service.itemStorage.UpdateItemArchived(ctx, itemID, archived)
	if err != nil {
		return err
	}

	if service.itemCache != nil {
		_ = service.itemCache.Delete(ctx, itemID)
	}

	return nil
}

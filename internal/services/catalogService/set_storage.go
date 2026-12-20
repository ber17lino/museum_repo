package catalogService

import (
	"context"
	"errors"
)

func (service *CatalogService) SetItemStorage(ctx context.Context, itemID uint64, storageID uint64) error {
	if itemID == 0 {
		return errors.New("id предмета должен быть больше 0")
	}

	err := service.itemStorage.UpdateItemStorage(ctx, itemID, storageID)
	if err != nil {
		return err
	}

	if service.itemCache != nil {
		_ = service.itemCache.Delete(ctx, itemID)
	}

	return nil
}

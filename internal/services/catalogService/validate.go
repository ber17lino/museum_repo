package catalogService

import (
	"errors"

	"museum/internal/models"
)

func (service *CatalogService) validateItems(items []*models.MuseumItem) error {
	if len(items) == 0 {
		return errors.New("список музейных предметов пустой")
	}

	for _, item := range items {
		if item.ID == 0 {
			return errors.New("id предмета должен быть больше 0")
		}
		if len(item.Name) < service.minNameLen || len(item.Name) > service.maxNameLen {
			return errors.New("название не должно быть пустым или слишком длинным")
		}
	}

	return nil
}

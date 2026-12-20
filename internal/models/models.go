package models

type MuseumItem struct {
	ID             uint64 `json:"id"`
	Name           string `json:"name"`
	StorageID      uint64 `json:"storage_id"`
	Archived       bool   `json:"archived"`
	Material       string `json:"material"`
	Dimensions     string `json:"dimensions"`
	Weight         string `json:"weight"`
	Period         string `json:"period"`
	Condition      string `json:"condition"`
	AdditionalInfo string `json:"additional_info"`
}

type LocationEvent struct {
	ItemID    uint64 `json:"item_id"`
	StorageID uint64 `json:"storage_id"`
}

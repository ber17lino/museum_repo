package models

type Storage struct {
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Movement struct {
	ID            uint64 `json:"id"`
	ItemID        uint64 `json:"item_id"`
	FromStorageID uint64 `json:"from_storage_id"`
	ToStorageID   uint64 `json:"to_storage_id"`
	MovedAt       string `json:"moved_at"`
	Reason        string `json:"reason"`
}

package dto

// RejectReaderResponse - status отражает фактический итог (почти всегда
// "rejected" - кроме идемпотентного повторного вызова, см. комментарий у
// reject.go: решение пользователя, 2026-12-15).
type RejectReaderResponse struct {
	Status string `json:"status"`
}

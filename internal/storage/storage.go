package storage

import (
	"context"
	"errors"
)

// ErrNotFound - объекта с таким ключом нет в бакете. Реализации Download
// обязаны возвращать именно эту (обёрнутую errors.Is-совместимо) ошибку
// для "ключ не существует", а не отдавать её как есть (например,
// NoSuchKey у MinIO/S3) - вызывающий код (см. manager/reader.Approve)
// отличает "фото не нашлось" (не фатально, пропускаем) от прочих ошибок
// бэкенда хранилища.
var ErrNotFound = errors.New("object not found")

// Store - хранилище бинарных объектов (MinIO/S3) для фото читателей.
// reader-client/reader хранят только PhotoKey (ссылку на объект), сами
// байты через gRPC не передаются - их загружает caller (registration-api,
// workstation-api) напрямую в Store.
type Store interface {
	Upload(ctx context.Context, key string, data []byte, contentType string) error
	Download(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

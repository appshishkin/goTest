package repository

import (
	"context"
	"errors"

	"link-storage-service/internal/domain"
)

var ErrNotFound = errors.New("link not found")

// LinkRepository описывает контракт хранилища ссылок.
// Service работает только с этим интерфейсом, а не с конкретной БД.
type LinkRepository interface {
	Create(ctx context.Context, shortCode, originalURL string) error
	GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error)
	GetAndIncrementVisits(ctx context.Context, shortCode string) (domain.Link, error)
	List(ctx context.Context, limit, offset int) ([]domain.Link, error)
	DeleteByShortCode(ctx context.Context, shortCode string) error
}

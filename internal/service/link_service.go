package service

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"

	"link-storage-service/internal/cache"
	"link-storage-service/internal/domain"
	"link-storage-service/internal/repository"
	sqliterepo "link-storage-service/internal/repository/sqlite"
)

const (
	shortCodeLength = 6
	maxCodeAttempts = 10
)

var alphabet = []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

// LinkService инкапсулирует бизнес-логику и оркестрирует repository + cache.
type LinkService struct {
	repo  repository.LinkRepository
	cache cache.LinkCache
}

// NewLinkService собирает зависимости сервисного слоя.
func NewLinkService(repo repository.LinkRepository, cache cache.LinkCache) *LinkService {
	return &LinkService{repo: repo, cache: cache}
}

// Create валидирует URL, генерирует short code и сохраняет ссылку.
// При коллизии short code делает повторную попытку.
func (s *LinkService) Create(ctx context.Context, rawURL string) (string, error) {
	if !isValidURL(rawURL) {
		return "", errors.New("invalid url")
	}

	for i := 0; i < maxCodeAttempts; i++ {
		code, err := generateShortCode(shortCodeLength)
		if err != nil {
			return "", err
		}

		err = s.repo.Create(ctx, code, rawURL)
		if err == nil {
			s.cache.Set(code, rawURL)
			return code, nil
		}

		if sqliterepo.IsUniqueViolation(err) {
			continue
		}
		return "", err
	}

	return "", errors.New("unable to generate unique short code")
}

// GetOriginalAndIncrement увеличивает счетчик визитов и возвращает URL + visits.
// Кеш здесь используется как ускоритель повторных чтений.
func (s *LinkService) GetOriginalAndIncrement(ctx context.Context, shortCode string) (string, int64, error) {
	link, err := s.repo.GetAndIncrementVisits(ctx, shortCode)
	if err != nil {
		return "", 0, err
	}

	if _, ok := s.cache.Get(shortCode); !ok {
		s.cache.Set(shortCode, link.OriginalURL)
	}

	return link.OriginalURL, link.Visits, nil
}

// List применяет safe-ограничения пагинации и делегирует чтение в repository.
func (s *LinkService) List(ctx context.Context, limit, offset int) ([]domain.Link, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

// Delete удаляет запись в БД и инвалидирует кеш.
func (s *LinkService) Delete(ctx context.Context, shortCode string) error {
	if err := s.repo.DeleteByShortCode(ctx, shortCode); err != nil {
		return err
	}
	s.cache.Delete(shortCode)
	return nil
}

// Stats возвращает данные ссылки без изменения счетчиков.
func (s *LinkService) Stats(ctx context.Context, shortCode string) (domain.Link, error) {
	return s.repo.GetByShortCode(ctx, shortCode)
}

// isValidURL проверяет, что URL корректный и содержит схему + хост.
func isValidURL(rawURL string) bool {
	parsed, err := url.ParseRequestURI(rawURL)
	return err == nil && parsed.Scheme != "" && parsed.Host != ""
}

// generateShortCode создает случайный base62-код фиксированной длины.
func generateShortCode(n int) (string, error) {
	b := make([]byte, n)
	r := make([]byte, n)
	if _, err := rand.Read(r); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = alphabet[int(r[i])%len(alphabet)]
	}
	return string(b), nil
}

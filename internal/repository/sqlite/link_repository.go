package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"link-storage-service/internal/domain"
	"link-storage-service/internal/repository"
)

type LinkRepository struct {
	db *sql.DB
}

// NewLinkRepository создает SQLite-репозиторий.
func NewLinkRepository(db *sql.DB) *LinkRepository {
	return &LinkRepository{db: db}
}

// InitSchema создает таблицу links при первом запуске.
func (r *LinkRepository) InitSchema() error {
	const schema = `
CREATE TABLE IF NOT EXISTS links (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	short_code TEXT NOT NULL UNIQUE,
	original_url TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	visits INTEGER NOT NULL DEFAULT 0
);`
	_, err := r.db.Exec(schema)
	return err
}

// Create вставляет новую ссылку в БД.
func (r *LinkRepository) Create(ctx context.Context, shortCode, originalURL string) error {
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO links (short_code, original_url) VALUES (?, ?)`,
		shortCode,
		originalURL,
	)
	return err
}

// GetByShortCode читает ссылку по коду без изменения visits.
func (r *LinkRepository) GetByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, short_code, original_url, created_at, visits FROM links WHERE short_code = ?`,
		shortCode,
	)

	var l domain.Link
	if err := row.Scan(&l.ID, &l.ShortCode, &l.OriginalURL, &l.CreatedAt, &l.Visits); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Link{}, repository.ErrNotFound
		}
		return domain.Link{}, err
	}
	return l, nil
}

// GetAndIncrementVisits атомарно увеличивает visits и возвращает обновленную запись.
// Используется транзакция для конкурентно-безопасного поведения.
func (r *LinkRepository) GetAndIncrementVisits(ctx context.Context, shortCode string) (domain.Link, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Link{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE links SET visits = visits + 1 WHERE short_code = ?`, shortCode)
	if err != nil {
		return domain.Link{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.Link{}, err
	}
	if affected == 0 {
		return domain.Link{}, repository.ErrNotFound
	}

	row := tx.QueryRowContext(
		ctx,
		`SELECT id, short_code, original_url, created_at, visits FROM links WHERE short_code = ?`,
		shortCode,
	)
	var l domain.Link
	if err := row.Scan(&l.ID, &l.ShortCode, &l.OriginalURL, &l.CreatedAt, &l.Visits); err != nil {
		return domain.Link{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Link{}, err
	}
	return l, nil
}

// List возвращает список ссылок с пагинацией и сортировкой по убыванию id.
func (r *LinkRepository) List(ctx context.Context, limit, offset int) ([]domain.Link, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, short_code, original_url, created_at, visits
		 FROM links
		 ORDER BY id DESC
		 LIMIT ? OFFSET ?`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Link, 0, limit)
	for rows.Next() {
		var l domain.Link
		if err := rows.Scan(&l.ID, &l.ShortCode, &l.OriginalURL, &l.CreatedAt, &l.Visits); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteByShortCode удаляет ссылку по short_code.
func (r *LinkRepository) DeleteByShortCode(ctx context.Context, shortCode string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM links WHERE short_code = ?`, shortCode)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// IsUniqueViolation определяет ошибку коллизии уникального ключа short_code.
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// Compile-time check: структура реализует контракт repository.LinkRepository.
var _ repository.LinkRepository = (*LinkRepository)(nil)

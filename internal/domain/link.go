package domain

import "time"

// Link - доменная сущность короткой ссылки.
// Используется во всех слоях как единая модель данных.
type Link struct {
	ID          int64     `json:"id"`
	ShortCode   string    `json:"short_code"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	Visits      int64     `json:"visits"`
}

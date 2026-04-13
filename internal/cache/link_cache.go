package cache

import "sync"

// LinkCache задает минимальный контракт кеша short_code -> original_url.
type LinkCache interface {
	Get(shortCode string) (string, bool)
	Set(shortCode, originalURL string)
	Delete(shortCode string)
}

// MemoryLinkCache - простой потокобезопасный in-memory кеш.
type MemoryLinkCache struct {
	mu   sync.RWMutex
	data map[string]string
}

// NewMemoryLinkCache создает пустой кеш.
func NewMemoryLinkCache() *MemoryLinkCache {
	return &MemoryLinkCache{
		data: make(map[string]string),
	}
}

// Get читает значение под read-lock, чтобы не блокировать параллельные чтения.
func (c *MemoryLinkCache) Get(shortCode string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[shortCode]
	return v, ok
}

// Set обновляет кеш под write-lock.
func (c *MemoryLinkCache) Set(shortCode, originalURL string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[shortCode] = originalURL
}

// Delete удаляет запись из кеша под write-lock.
func (c *MemoryLinkCache) Delete(shortCode string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, shortCode)
}

package memory

import (
	"sync"

	"github.com/prathibha97/tiny-link/internal/shortener"
)

type Repository struct {
	mu   sync.RWMutex
	urls map[string]shortener.URLMapping
}

func NewRepository() *Repository {
	return &Repository{
		urls: make(map[string]shortener.URLMapping),
	}
}

func (r *Repository) Save(mapping shortener.URLMapping) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.urls[mapping.Code] = mapping
}

func (r *Repository) Get(code string) (shortener.URLMapping, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	mapping, ok := r.urls[code]
	return mapping, ok
}

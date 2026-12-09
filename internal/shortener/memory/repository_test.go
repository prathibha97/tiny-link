package memory

import (
	"fmt"
	"sync"
	"testing"

	"github.com/prathibha97/tiny-link/internal/shortener"
)

func TestURLStoreSaveAndGet(t *testing.T) {
	store := NewRepository()

	want := shortener.URLMapping{
		Code:   "go123",
		OriginalURL: "https://go.dev",
	}

	store.Save(want)

	got, ok := store.Get("go123")
	if !ok {
		t.Fatal("expected mapping to exist")
	}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestURLStoreGetMissing(t *testing.T) {
	store := NewRepository()

	_, ok := store.Get("missing")
	if ok {
		t.Fatal("expected missing mapping to return false")
	}
}

func TestURLStoreConcurrentAccess(t *testing.T) {
	store := NewRepository()

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			code := fmt.Sprintf("code-%d", i)

			store.Save(shortener.URLMapping{
				Code:   code,
				OriginalURL: "https://go.dev",
			})
			store.Get(code)
		}(i)
	}
	wg.Wait()
}

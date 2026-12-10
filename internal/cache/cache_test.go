package cache_test

import (
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prathibha97/tiny-link/internal/cache"
)

func TestCacheSetAndGet(t *testing.T) {
	c := cache.New()

	want := "https://example.com"

	c.Set("abc", want, time.Hour)

	got, ok := c.Get("abc")
	if !ok || got != want {
		t.Fatalf("Get(%q) = (%q, %t), want (%q, true)", "abc", got, ok, want)
	}
}

func TestCacheGetMissing(t *testing.T) {
	c := cache.New()
	key := "missing"

	got, ok := c.Get(key)
	if ok || got != "" {
		t.Fatalf("Get(%q) = (%q, %t), want empty value and false", key, got, ok)
	}
}

func TestCacheDelete(t *testing.T) {
	c := cache.New()
	key := "abc"
	want := "https://example.com"
	c.Set(key, want, time.Hour)

	if got, ok := c.Get(key); !ok || got != want {
		t.Fatalf("before Delete: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, want)
	}

	c.Delete(key)

	if got, ok := c.Get(key); ok || got != "" {
		t.Fatalf("after Delete: Get(%q) = (%q, %t), want empty value and false", key, got, ok)
	}
}

func TestCacheImmediateExpiry(t *testing.T) {
	tests := []struct {
		name string
		ttl  time.Duration
	}{
		{name: "zero", ttl: 0},
		{name: "negative", ttl: -time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := cache.New()
				c.Set("abc", "https://example.com", tt.ttl)

				if got, ok := c.Get("abc"); ok || got != "" {
					t.Fatalf("Get after Set with TTL %v = (%q, %t), want empty value and false", tt.ttl, got, ok)
				}
			})
		})
	}
}

func TestCacheExpiresAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := cache.New()
		const key = "abc"
		const want = "https://example.com"
		const ttl = time.Second
		c.Set(key, want, ttl)

		// Inside synctest, Sleep advances the fake clock.
		time.Sleep(ttl - time.Nanosecond)
		if got, ok := c.Get(key); !ok || got != want {
			t.Fatalf("before deadline: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, want)
		}

		time.Sleep(time.Nanosecond)
		if got, ok := c.Get(key); ok || got != "" {
			t.Fatalf("at deadline: Get(%q) = (%q, %t), want empty value and false", key, got, ok)
		}
	})
}

func TestCacheConcurrentAccess(t *testing.T) {
	c := cache.New()
	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start

			key := fmt.Sprintf("key-%d", i)
			want := "https://example.com/" + key
			c.Set(key, want, time.Hour)

			if got, ok := c.Get(key); !ok || got != want {
				t.Errorf("before Delete: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, want)
			}

			c.Delete(key)
			if got, ok := c.Get(key); ok || got != "" {
				t.Errorf("after Delete: Get(%q) = (%q, %t), want empty value and false", key, got, ok)
			}
		}(i)
	}

	close(start)
	wg.Wait()
}

func TestCacheOverwrite(t *testing.T) {
	c := cache.New()
	const (
		key            = "abc"
		originalURL    = "https://example.com"
		replacementURL = "https://go.dev"
		ttl            = time.Hour
	)

	c.Set(key, originalURL, ttl)
	if got, ok := c.Get(key); !ok || got != originalURL {
		t.Fatalf("before overwrite: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, originalURL)
	}

	c.Set(key, replacementURL, ttl)
	if got, ok := c.Get(key); !ok || got != replacementURL {
		t.Fatalf("after overwrite: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, replacementURL)
	}
}

func TestCacheTTLReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := cache.New()
		const (
			key            = "abc"
			originalURL    = "https://example.com"
			replacementURL = "https://go.dev"
			originalTTL    = 10 * time.Second
			overwriteAfter = 5 * time.Second
			replacementTTL = 20 * time.Second
		)

		start := time.Now()
		originalDeadline := start.Add(originalTTL)
		replacementDeadline := start.Add(overwriteAfter + replacementTTL)

		c.Set(key, originalURL, originalTTL)
		if got, ok := c.Get(key); !ok || got != originalURL {
			t.Fatalf("before overwrite: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, originalURL)
		}

		time.Sleep(overwriteAfter)
		c.Set(key, replacementURL, replacementTTL)
		if got, ok := c.Get(key); !ok || got != replacementURL {
			t.Fatalf("after overwrite: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, replacementURL)
		}

		time.Sleep(time.Until(originalDeadline))
		if got, ok := c.Get(key); !ok || got != replacementURL {
			t.Fatalf("at original expiry: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, replacementURL)
		}

		time.Sleep(time.Until(replacementDeadline.Add(-time.Nanosecond)))
		if got, ok := c.Get(key); !ok || got != replacementURL {
			t.Fatalf("just before replacement expiry: Get(%q) = (%q, %t), want (%q, true)", key, got, ok, replacementURL)
		}

		time.Sleep(time.Nanosecond)
		if got, ok := c.Get(key); ok || got != "" {
			t.Fatalf("at replacement expiry: Get(%q) = (%q, %t), want (%q, false)", key, got, ok, "")
		}
	})
}

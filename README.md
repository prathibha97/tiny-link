# Tiny Link

Tiny Link is a Go URL shortener backed by an in-memory repository. The
[cache package](internal/cache/cache.go) is a standalone string-to-string TTL
cache. The HTTP service currently uses the repository directly.

## Cache usage

From the repository root, save this as `cache_example.go` and run
`go run ./cache_example.go` with Go 1.27.2 or newer. The example lives inside the
module so it can import the `internal/cache` package.

```go
package main

import (
	"fmt"
	"time"

	"github.com/prathibha97/tiny-link/internal/cache"
)

func main() {
	c := cache.New()
	const key = "go"

	c.Set(key, "https://go.dev", time.Minute)
	url, ok := c.Get(key)
	fmt.Printf("initial:     %q, %t\n", url, ok)

	c.Set(key, "https://go.dev/doc/", 5*time.Minute)
	url, ok = c.Get(key)
	fmt.Printf("replacement: %q, %t\n", url, ok)

	c.Delete(key)
	url, ok = c.Get(key)
	fmt.Printf("deleted:     %q, %t\n", url, ok)
}
```

Expected output:

```text
initial:     "https://go.dev", true
replacement: "https://go.dev/doc/", true
deleted:     "", false
```

## TTL and lazy expiry

- `New()` initializes the cache. `Set(key, value, ttl)` stores a string and
  sets its expiry to the current time plus the TTL. Setting the same key
  replaces both the value and the expiry. A zero or negative TTL makes the
  new entry immediately expired.
- `Get(key)` returns `(value, true)` before the deadline. At or after the
  deadline, it deletes the expired entry and returns `("", false)`.
  A missing key also returns `("", false)`.
- `Delete(key)` removes the key immediately and is safe to call on a missing key.

Expiry is **lazy**. The cache has no background sweep or size limit, so an
expired entry can occupy memory until its key is looked up, overwritten, or
deleted.

## Why Get needs an exclusive lock

`Get` can write to the shared map when it deletes an expired entry. The
cache holds one `sync.Mutex` across the lookup, deadline check, and possible
deletion. This also prevents a concurrent `Set` from replacing the expired
entry between the check and the deletion. A shared read lock would allow
other readers to access the map during that deletion.

## Verify the cache

```sh
go test -race ./internal/cache -count=1
```

The cache tests use Go's fake clock to check overwrite and expiry boundaries
without waiting for the TTL in real time.

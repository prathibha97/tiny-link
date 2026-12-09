package shortener_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prathibha97/tiny-link/internal/shortener"
	"github.com/prathibha97/tiny-link/internal/shortener/memory"
)

const testBaseURL = "https://localhost:8080"

func newTestMux() *http.ServeMux {
	repo := memory.NewRepository()
	svc := shortener.NewService(repo)
	handler := shortener.NewHandler(svc, testBaseURL)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return mux
}

func TestCreateAndRedirect(t *testing.T) {
	mux := newTestMux()
	const destination = "https://go.dev"

	create := httptest.NewRecorder()
	mux.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/urls",
		strings.NewReader(`{"url":"https://go.dev"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201. Body: %s", create.Code, create.Body)
	}

	var response struct {
		Code        string `json:"code"`
		ShortURL    string `json:"short_url"`
		OriginalURL string `json:"original_url"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if response.Code == "" || response.OriginalURL != destination {
		t.Fatalf("unexpected create response: %+v", response)
	}
	if want := testBaseURL + "/" + response.Code; response.ShortURL != want {
		t.Fatalf("short URL = %q, want %q", response.ShortURL, want)
	}

	redirect := httptest.NewRecorder()
	mux.ServeHTTP(redirect, httptest.NewRequest(http.MethodGet, response.ShortURL, nil))
	if redirect.Code != http.StatusFound {
		t.Fatalf("GET status = %d, want 302. Body: %s", redirect.Code, redirect.Body)
	}
	if got := redirect.Header().Get("Location"); got != destination {
		t.Errorf("Location = %q, want %q", got, destination)
	}
}

func TestRedirectNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing123", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET status = %d, want 404. Body: %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Location"); got != "" {
		t.Errorf("unexpected Location header: %q", got)
	}
}

func TestCreateURLBadRequest(t *testing.T) {
	for _, tc := range []struct {
		name    string
		body    string
		message string
	}{
		{"invalid scheme", `{"url":"ftp://example.com/file"}`, "url must be an absolute HTTP or HTTPS URL"},
		{"malformed JSON", `{"url": }`, "invalid JSON request"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newTestMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/urls",
				strings.NewReader(tc.body)))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST status = %d, want 400. Body: %s", rec.Code, rec.Body)
			}
			var response struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if response.Error != tc.message {
				t.Errorf("error = %q, want %q", response.Error, tc.message)
			}
		})
	}
}

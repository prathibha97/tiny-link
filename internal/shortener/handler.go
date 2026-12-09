package shortener

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type Handler struct {
	svc     *Service
	baseURL string
}

type createURLRequest struct {
	URL string `json:"url"`
}

type createURLResponse struct {
	Code        string `json:"code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

func NewHandler(svc *Service, base_url string) *Handler {
	return &Handler{
		svc:     svc,
		baseURL: strings.TrimRight(base_url, "/"),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.redirect)
	mux.HandleFunc("POST /api/urls", h.create)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req createURLRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid JSON request",
		})
		return
	}

	// Reject trailing JSON values or other non-whitespace data.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "request must contain one JSON object",
		})
		return
	}

	new, err := h.svc.Create(req.URL)
	if err != nil {
		if errors.Is(err, ErrInvalidURL) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "url must be an absolute HTTP or HTTPS URL",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not generate short code"})
		return
	}

	writeJSON(w, http.StatusCreated, createURLResponse{
		Code:        new.Code,
		ShortURL:    h.baseURL + "/" + new.Code,
		OriginalURL: new.OriginalURL,
	})
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}

	mapping, err := h.svc.Get(code)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not resolve short code"})
		return
	}

	http.Redirect(w, r, mapping.OriginalURL, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

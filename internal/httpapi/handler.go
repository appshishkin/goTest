package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"link-storage-service/internal/repository"
	"link-storage-service/internal/service"
)

type Handler struct {
	service *service.LinkService
}

// NewHandler создает HTTP-обработчик с внедренным сервисом.
func NewHandler(service *service.LinkService) *Handler {
	return &Handler{service: service}
}

// Routes регистрирует публичные API-маршруты.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/links", h.handleLinks)
	mux.HandleFunc("/links/", h.handleLinkByCode)
	return mux
}

// handleLinks роутит запросы без path-параметров:
// POST /links и GET /links.
func (h *Handler) handleLinks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createLink(w, r)
	case http.MethodGet:
		h.listLinks(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleLinkByCode роутит операции над конкретным short_code:
// GET /links/{code}, DELETE /links/{code}, GET /links/{code}/stats.
func (h *Handler) handleLinkByCode(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/links/")
	path = strings.Trim(path, "/")
	if path == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	parts := strings.Split(path, "/")
	shortCode := parts[0]

	if len(parts) == 2 && parts[1] == "stats" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		h.stats(w, r, shortCode)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getOriginalURL(w, r, shortCode)
	case http.MethodDelete:
		h.deleteLink(w, r, shortCode)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// createLink читает JSON тела запроса и создает новую короткую ссылку.
func (h *Handler) createLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	code, err := h.service.Create(r.Context(), req.URL)
	if err != nil {
		if err.Error() == "invalid url" {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"short_code": code})
}

// getOriginalURL возвращает исходный URL и текущее visits.
func (h *Handler) getOriginalURL(w http.ResponseWriter, r *http.Request, shortCode string) {
	url, visits, err := h.service.GetOriginalAndIncrement(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "short code not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"url":    url,
		"visits": visits,
	})
}

// listLinks возвращает список ссылок с limit/offset.
func (h *Handler) listLinks(w http.ResponseWriter, r *http.Request) {
	limit := parseIntWithDefault(r.URL.Query().Get("limit"), 10)
	offset := parseIntWithDefault(r.URL.Query().Get("offset"), 0)

	links, err := h.service.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, links)
}

// deleteLink удаляет ссылку по short_code.
func (h *Handler) deleteLink(w http.ResponseWriter, r *http.Request, shortCode string) {
	if err := h.service.Delete(r.Context(), shortCode); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "short code not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// stats отдает полную статистику по одной ссылке.
func (h *Handler) stats(w http.ResponseWriter, r *http.Request, shortCode string) {
	link, err := h.service.Stats(r.Context(), shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "short code not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"short_code": link.ShortCode,
		"url":        link.OriginalURL,
		"visits":     link.Visits,
		"created_at": link.CreatedAt,
	})
}

// parseIntWithDefault безопасно парсит query-параметр в int.
func parseIntWithDefault(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

// writeJSON - единая точка отправки JSON-ответов.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// writeError отправляет JSON-ошибку в едином формате.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

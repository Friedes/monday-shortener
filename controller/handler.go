package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"mondayshortener/service"
)

type Handler struct {
	svc *service.ShortenerService
}

type shortenRequest struct {
	URL       string `json:"url"`
	ShortCode string `json:"short_code,omitempty"`
}

type updateRequest struct {
	URL string `json:"url"`
}

func NewHandler(svc *service.ShortenerService) *Handler {
	return &Handler{svc: svc}
}

// Shorten
// @Summary      Create a short URL
// @Description  Accepts an URL and optional custom short code
// @Tags         shortener
// @Accept       json
// @Produce      json
// @Param        payload  body      shortenRequest  true  "Shorten request"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {string}  string
// @Failure      409      {string}  string
// @Failure      500      {string}  string
// @Router       /shorten [post]
func (h *Handler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	item, err := h.svc.Shorten(r.Context(), service.ShortenInput{
		URL:       req.URL,
		ShortCode: req.ShortCode,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"short_url":  h.svc.BaseURL() + "/" + item.ShortCode,
		"short_code": item.ShortCode,
		"status":     item.Status,
	})
}

// Redirect
// @Summary      Redirect to original URL
// @Description  Increments call count and returns 307 to target
// @Tags         shortener
// @Param        short_code  path      string  true  "Short code"
// @Success      307         {string}  string
// @Failure      400         {string}  string
// @Failure      404         {string}  string
// @Failure      410         {string}  string
// @Failure      500         {string}  string
// @Router       /{short_code} [get]
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "short_code")
	item, err := h.svc.Redirect(r.Context(), code)
	if err != nil {
		writeError(w, err)
		return
	}
	http.Redirect(w, r, item.OriginalURL, http.StatusTemporaryRedirect)
}

// Info
// @Summary      Get short URL info
// @Tags         shortener
// @Produce      json
// @Param        short_code  path      string  true  "Short code"
// @Success      200         {object}  service.InfoResult
// @Failure      400         {string}  string
// @Failure      404         {string}  string
// @Failure      410         {string}  string
// @Failure      500         {string}  string
// @Router       /info/{short_code} [get]
func (h *Handler) Info(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "short_code")
	result, err := h.svc.Info(r.Context(), code)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// Update
// @Summary      Update destination URL
// @Tags         shortener
// @Accept       json
// @Produce      json
// @Param        short_code  path      string        true  "Short code"
// @Param        payload     body      updateRequest true  "New URL"
// @Success      200         {object}  map[string]string
// @Failure      400         {string}  string
// @Failure      404         {string}  string
// @Failure      410         {string}  string
// @Failure      500         {string}  string
// @Router       /{short_code} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "short_code")
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if _, err := h.svc.Update(r.Context(), code, req.URL); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

// Delete
// @Summary      Disable a short URL
// @Tags         shortener
// @Produce      json
// @Param        short_code  path      string  true  "Short code"
// @Success      200         {object}  map[string]string
// @Failure      400         {string}  string
// @Failure      404         {string}  string
// @Failure      410         {string}  string
// @Failure      500         {string}  string
// @Router       /{short_code} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "short_code")
	if _, err := h.svc.Delete(r.Context(), code); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

// Health
// @Summary  Health check
// @Tags     health
// @Produce  json
// @Success  200  {object}  map[string]string
// @Router   /health [get]
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeError(w http.ResponseWriter, err error) {
	var status int
	switch {
	case errors.Is(err, service.ErrInvalidURL), errors.Is(err, service.ErrInvalidCode), errors.Is(err, service.ErrMissingShortCode):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrCodeExists):
		status = http.StatusConflict
	case errors.Is(err, service.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrDeleted):
		status = http.StatusGone
	case errors.Is(err, service.ErrUnauthorized):
		status = http.StatusUnauthorized
	default:
		status = http.StatusInternalServerError
	}
	http.Error(w, err.Error(), status)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

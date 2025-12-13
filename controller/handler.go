package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"mondayshortener/service"
	"mondayshortener/version"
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
func (h *Handler) Shorten(c *gin.Context) {
	var req shortenRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	item, err := h.svc.Shorten(c.Request.Context(), service.ShortenInput{
		URL:       req.URL,
		ShortCode: req.ShortCode,
	})
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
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
func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("short_code")
	item, err := h.svc.Redirect(c.Request.Context(), code)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Redirect(http.StatusTemporaryRedirect, item.OriginalURL)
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
func (h *Handler) Info(c *gin.Context) {
	code := c.Param("short_code")
	result, err := h.svc.Info(c.Request.Context(), code)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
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
func (h *Handler) Update(c *gin.Context) {
	code := c.Param("short_code")
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if _, err := h.svc.Update(c.Request.Context(), code, req.URL); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "updated"})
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
func (h *Handler) Delete(c *gin.Context) {
	code := c.Param("short_code")
	if _, err := h.svc.Delete(c.Request.Context(), code); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// Health
// @Summary  Health check
// @Tags     health
// @Produce  json
// @Success  200  {object}  map[string]string
// @Router   /health [get]
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Version
// @Summary  Get version information
// @Tags     system
// @Produce  json
// @Success  200  {object}  version.Info
// @Router   /version [get]
func (h *Handler) Version(c *gin.Context) {
	c.JSON(http.StatusOK, version.Get())
}

func writeError(c *gin.Context, err error) {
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
	c.JSON(status, gin.H{"error": err.Error()})
}

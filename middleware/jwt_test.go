package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestJWTMiddlewareWithSecret(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "secret"
	handler := JWT(secret)

	r := gin.New()
	r.Use(handler)
	r.POST("/shorten", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rr.Code)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "test",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	signed, _ := token.SignedString([]byte(secret))

	reqAuth := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	reqAuth.Header.Set("Authorization", "Bearer "+signed)
	rr2 := httptest.NewRecorder()
	r.ServeHTTP(rr2, reqAuth)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 with token, got %d", rr2.Code)
	}
}

func TestJWTMiddlewareBypass(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := JWT("secret")
	r := gin.New()
	r.Use(handler)
	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for health, got %d", rr.Code)
	}
}

func TestJWTMiddlewarePublicRedirect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := JWT("secret")
	r := gin.New()
	r.Use(handler)
	r.GET("/abc", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/abc", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for public redirect, got %d", rr.Code)
	}
}

func TestJWTMiddlewareDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := JWT("")
	r := gin.New()
	r.Use(handler)
	r.POST("/shorten", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 when jwt disabled, got %d", rr.Code)
	}
}

func TestJWTMiddlewareInvalidSignature(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "secret"
	handler := JWT(secret)
	r := gin.New()
	r.Use(handler)
	r.POST("/shorten", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	token := jwt.New(jwt.SigningMethodNone)
	signed, _ := token.SignedString(jwt.UnsafeAllowNoneSignatureType)

	req := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad signature, got %d", rr.Code)
	}
}

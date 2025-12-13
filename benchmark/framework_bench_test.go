//go:build benchmark
// +build benchmark

package benchmark

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func setupChiRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	// Logger disabled for benchmark
	r.Use(middleware.Recoverer)
	r.Post("/shorten", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL       string `json:"url"`
			ShortCode string `json:"short_code,omitempty"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"short_code": "test1"})
	})
	r.Get("/info/{short_code}", func(w http.ResponseWriter, r *http.Request) {
		code := chi.URLParam(r, "short_code")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"short_code": code})
	})
	r.Get("/{short_code}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com", http.StatusTemporaryRedirect)
	})
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	return r
}

func setupGinRouter() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/shorten", func(c *gin.Context) {
		var req struct {
			URL       string `json:"url"`
			ShortCode string `json:"short_code,omitempty"`
		}
		c.ShouldBindJSON(&req)
		c.JSON(http.StatusCreated, gin.H{"short_code": "test1"})
	})
	r.GET("/info/:short_code", func(c *gin.Context) {
		code := c.Param("short_code")
		c.JSON(http.StatusOK, gin.H{"short_code": code})
	})
	r.GET("/:short_code", func(c *gin.Context) {
		c.Redirect(http.StatusTemporaryRedirect, "https://example.com")
	})
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}

// BenchmarkSimpleGET compares simple GET requests
func BenchmarkSimpleGET_Chi(b *testing.B) {
	router := setupChiRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

func BenchmarkSimpleGET_Gin(b *testing.B) {
	router := setupGinRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

// BenchmarkPOST compares POST with JSON body
func BenchmarkPOST_Chi(b *testing.B) {
	router := setupChiRouter()
	body := `{"url":"https://example.com"}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

func BenchmarkPOST_Gin(b *testing.B) {
	router := setupGinRouter()
	body := `{"url":"https://example.com"}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

// BenchmarkPathParam compares path parameter extraction
func BenchmarkPathParam_Chi(b *testing.B) {
	router := setupChiRouter()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/info/test123", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

func BenchmarkPathParam_Gin(b *testing.B) {
	router := setupGinRouter()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/info/test123", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

// BenchmarkRedirect compares redirect performance
func BenchmarkRedirect_Chi(b *testing.B) {
	router := setupChiRouter()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test123", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

func BenchmarkRedirect_Gin(b *testing.B) {
	router := setupGinRouter()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test123", nil)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

// BenchmarkConcurrent compares concurrent request handling
func BenchmarkConcurrent_Chi(b *testing.B) {
	router := setupChiRouter()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		for pb.Next() {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
		}
	})
}

func BenchmarkConcurrent_Gin(b *testing.B) {
	router := setupGinRouter()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		for pb.Next() {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
		}
	})
}

// BenchmarkJSONEncoding compares JSON encoding performance
func BenchmarkJSONEncoding_Chi(b *testing.B) {
	router := setupChiRouter()
	body := `{"url":"https://example.com"}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

func BenchmarkJSONEncoding_Gin(b *testing.B) {
	router := setupGinRouter()
	body := `{"url":"https://example.com"}`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}
}

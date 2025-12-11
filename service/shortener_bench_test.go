package service

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"mondayshortener/repository"
)

type sequentialGen struct {
	n int
}

func (g *sequentialGen) Generate(_ int) string {
	g.n++
	return "code" + strconv.Itoa(g.n)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestService() *ShortenerService {
	repo := repository.NewMapRepository()
	gen := &sequentialGen{}
	svc := NewShortenerService(
		repo,
		"http://localhost:8080",
		WithCodeGenerator(gen),
		WithHTTPClient(&http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			}),
		}),
	)
	return svc
}

func BenchmarkShorten(b *testing.B) {
	ctx := context.Background()
	svc := newTestService()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := svc.Shorten(ctx, ShortenInput{
			URL: "https://example.com/" + strconv.Itoa(i),
		})
		if err != nil {
			b.Fatalf("Shorten failed: %v", err)
		}
	}
}

func BenchmarkRedirect(b *testing.B) {
	ctx := context.Background()
	svc := newTestService()

	item, err := svc.Shorten(ctx, ShortenInput{URL: "https://example.com"})
	if err != nil {
		b.Fatalf("setup shorten failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := svc.Redirect(ctx, item.ShortCode); err != nil {
			b.Fatalf("Redirect failed: %v", err)
		}
	}
}

func BenchmarkInfo(b *testing.B) {
	ctx := context.Background()
	svc := newTestService()

	item, err := svc.Shorten(ctx, ShortenInput{URL: "https://example.com"})
	if err != nil {
		b.Fatalf("setup shorten failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := svc.Info(ctx, item.ShortCode); err != nil {
			b.Fatalf("Info failed: %v", err)
		}
	}
}

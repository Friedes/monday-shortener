package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"mondayshortener/controller"
	"mondayshortener/repository"
	"mondayshortener/service"
)

type testGen struct{ code string }

func (t testGen) Generate(n int) string { return t.code }

func TestRouterRoutes(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := service.NewShortenerService(repo, "http://base", service.WithCodeGenerator(testGen{code: "abcd1"}))
	h := controller.NewHandler(svc)
	r := New(h, "")

	paths := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/shorten"},
		{http.MethodGet, "/info/test"},
		{http.MethodGet, "/abc"},
		{http.MethodPut, "/abc"},
		{http.MethodDelete, "/abc"},
		{http.MethodGet, "/health"},
	}
	for _, p := range paths {
		req := httptest.NewRequest(p.method, p.path, nil)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code == 0 {
			t.Fatalf("no response for %s %s", p.method, p.path)
		}
	}
}

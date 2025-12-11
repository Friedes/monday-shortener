package controller_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"mondayshortener/controller"
	"mondayshortener/repository"
	"mondayshortener/router"
	"mondayshortener/service"
)

type stubGenerator struct {
	code string
}

func (s stubGenerator) Generate(n int) string { return s.code }

type staticTransport struct {
	status int
}

func (s staticTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: s.status,
		Body:       http.NoBody,
		Header:     make(http.Header),
	}, nil
}

func newTestServer(jwtSecret string) (*httptest.Server, *service.ShortenerService) {
	repo := repository.NewMapRepository()
	client := &http.Client{Transport: staticTransport{status: 200}}
	svc := service.NewShortenerService(repo, "http://localhost:8080",
		service.WithCodeGenerator(stubGenerator{code: "stubc"}),
		service.WithHTTPClient(client),
	)
	h := controller.NewHandler(svc)
	r := router.New(h, jwtSecret)
	return httptest.NewServer(r), svc
}

func TestShortenAndInfoFlow(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()

	body := `{"url":"https://example.com"}`
	resp, err := http.Post(ts.URL+"/shorten", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("post shorten failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	var shortenResp map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&shortenResp)
	resp.Body.Close()

	code, _ := shortenResp["short_code"].(string)
	infoResp, err := http.Get(ts.URL + "/info/" + code)
	if err != nil {
		t.Fatalf("get info failed: %v", err)
	}
	if infoResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", infoResp.StatusCode)
	}
}

func TestRedirectAndDeleteFlow(t *testing.T) {
	ts, svc := newTestServer("")
	defer ts.Close()

	item, err := svc.Shorten(context.Background(), service.ShortenInput{URL: "https://example.com", ShortCode: "go123"})
	if err != nil {
		t.Fatalf("shorten failed: %v", err)
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	redirectResp, err := client.Get(ts.URL + "/" + item.ShortCode)
	if err != nil {
		t.Fatalf("redirect failed: %v", err)
	}
	if redirectResp.StatusCode != http.StatusTemporaryRedirect {
		t.Fatalf("expected 307, got %d", redirectResp.StatusCode)
	}
	if loc := redirectResp.Header.Get("Location"); loc != item.OriginalURL {
		t.Fatalf("unexpected location %s", loc)
	}

	// delete then redirect should return 410
	if _, err := svc.Delete(context.Background(), item.ShortCode); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	redirectResp2, _ := client.Get(ts.URL + "/" + item.ShortCode)
	if redirectResp2.StatusCode != http.StatusGone {
		t.Fatalf("expected 410 after delete, got %d", redirectResp2.StatusCode)
	}
}

func TestUpdateFlow(t *testing.T) {
	ts, svc := newTestServer("")
	defer ts.Close()
	item, err := svc.Shorten(context.Background(), service.ShortenInput{URL: "https://example.com", ShortCode: "up123"})
	if err != nil {
		t.Fatalf("shorten failed: %v", err)
	}

	reqBody := `{"url":"https://golang.org"}`
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/"+item.ShortCode, bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestJWTMiddleware(t *testing.T) {
	secret := "secret"
	ts, _ := newTestServer(secret)
	defer ts.Close()

	body := `{"url":"https://example.com"}`
	resp, _ := http.Post(ts.URL+"/shorten", "application/json", bytes.NewBufferString(body))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "test",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	signed, _ := token.SignedString([]byte(secret))

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/shorten", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+signed)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post with token failed: %v", err)
	}
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 with token, got %d", resp2.StatusCode)
	}
}

func TestShortenBadBody(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	resp, _ := http.Post(ts.URL+"/shorten", "application/json", bytes.NewBufferString("{"))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	body := `{"url":"://bad"}`
	resp, _ := http.Post(ts.URL+"/shorten", "application/json", bytes.NewBufferString(body))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUpdateNotFound(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/missing", bytes.NewBufferString(`{"url":"https://example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestDeleteNotFound(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/missing", nil)
	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestHealth(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/health")
	if err != nil {
		t.Fatalf("health request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRedirectDeletedReturnsGone(t *testing.T) {
	ts, svc := newTestServer("")
	defer ts.Close()
	item, err := svc.Shorten(context.Background(), service.ShortenInput{URL: "https://example.com", ShortCode: "gone1"})
	if err != nil {
		t.Fatalf("shorten failed: %v", err)
	}
	_, _ = svc.Delete(context.Background(), item.ShortCode)
	client := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	resp, _ := client.Get(ts.URL + "/" + item.ShortCode)
	if resp.StatusCode != http.StatusGone {
		t.Fatalf("expected 410, got %d", resp.StatusCode)
	}
}

func TestUpdateBadBody(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/abc", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestInfoNotFound(t *testing.T) {
	ts, _ := newTestServer("")
	defer ts.Close()
	resp, _ := http.Get(ts.URL + "/info/unknown")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

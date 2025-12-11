package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"mondayshortener/model"
	"mondayshortener/repository"
)

type stubGenerator struct {
	code string
}

func (s stubGenerator) Generate(n int) string {
	return s.code
}

type fakeTransport struct {
	status int
	err    error
}

func (f fakeTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &http.Response{
		StatusCode: f.status,
		Body:       http.NoBody,
		Header:     make(http.Header),
	}, nil
}

type alwaysExistsRepo struct{}

func (alwaysExistsRepo) Save(context.Context, model.ShortURL) error           { return nil }
func (alwaysExistsRepo) Get(context.Context, string) (*model.ShortURL, error) { return nil, nil }
func (alwaysExistsRepo) Exists(context.Context, string) (bool, error)         { return true, nil }
func (alwaysExistsRepo) IncrementCall(context.Context, string) error          { return nil }

type failingSaveRepo struct{}

func (failingSaveRepo) Save(context.Context, model.ShortURL) error           { return errors.New("save fail") }
func (failingSaveRepo) Get(context.Context, string) (*model.ShortURL, error) { return nil, nil }
func (failingSaveRepo) Exists(context.Context, string) (bool, error)         { return false, nil }
func (failingSaveRepo) IncrementCall(context.Context, string) error          { return nil }

type failingExistsRepo struct{}

func (failingExistsRepo) Save(context.Context, model.ShortURL) error           { return nil }
func (failingExistsRepo) Get(context.Context, string) (*model.ShortURL, error) { return nil, nil }
func (failingExistsRepo) Exists(context.Context, string) (bool, error) {
	return false, errors.New("exists fail")
}
func (failingExistsRepo) IncrementCall(context.Context, string) error { return nil }

type captureGen struct {
	code string
	gotN int
}

func (c *captureGen) Generate(n int) string {
	c.gotN = n
	return c.code
}

type getErrorRepo struct{}

func (getErrorRepo) Save(context.Context, model.ShortURL) error { return nil }
func (getErrorRepo) Get(context.Context, string) (*model.ShortURL, error) {
	return nil, errors.New("get fail")
}
func (getErrorRepo) Exists(context.Context, string) (bool, error) { return false, nil }
func (getErrorRepo) IncrementCall(context.Context, string) error  { return nil }

type incrErrorRepo struct {
	item model.ShortURL
}

func (r incrErrorRepo) Save(context.Context, model.ShortURL) error           { return nil }
func (r incrErrorRepo) Get(context.Context, string) (*model.ShortURL, error) { return &r.item, nil }
func (r incrErrorRepo) Exists(context.Context, string) (bool, error)         { return true, nil }
func (r incrErrorRepo) IncrementCall(context.Context, string) error          { return errors.New("incr fail") }

func TestShortenAutoGenerate(t *testing.T) {
	repo := repository.NewMapRepository()
	gen := stubGenerator{code: "abc123"}
	svc := NewShortenerService(repo, "http://base", WithCodeGenerator(gen))

	item, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.ShortCode != "abc123" {
		t.Fatalf("expected code abc123, got %s", item.ShortCode)
	}
}

func TestWithCodeLengthOption(t *testing.T) {
	repo := repository.NewMapRepository()
	gen := &captureGen{code: "abc123"}
	svc := NewShortenerService(repo, "http://base", WithCodeGenerator(gen), WithCodeLength(8))
	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com"}); err != nil {
		t.Fatalf("shorten failed: %v", err)
	}
	if gen.gotN != 8 {
		t.Fatalf("expected generator called with 8, got %d", gen.gotN)
	}
}

func TestWithMaxTriesOption(t *testing.T) {
	svc := NewShortenerService(repository.NewMapRepository(), "http://base", WithMaxTries(2))
	if svc.maxTries != 2 {
		t.Fatalf("expected maxTries 2, got %d", svc.maxTries)
	}
}

func TestBaseURLTrim(t *testing.T) {
	svc := NewShortenerService(repository.NewMapRepository(), "http://base/")
	if svc.BaseURL() != "http://base" {
		t.Fatalf("expected trimmed base url, got %s", svc.BaseURL())
	}
}

func TestRandGeneratorLength(t *testing.T) {
	g := RandGenerator{}
	code := g.Generate(10)
	if len(code) != 10 {
		t.Fatalf("expected length 10, got %d", len(code))
	}
}

func TestShortenCustomCodeExists(t *testing.T) {
	repo := repository.NewMapRepository()
	_ = repo.Save(context.Background(), model.ShortURL{ShortCode: "dup1"})
	svc := NewShortenerService(repo, "http://base")

	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com", ShortCode: "dup1"}); !errors.Is(err, ErrCodeExists) {
		t.Fatalf("expected ErrCodeExists, got %v", err)
	}
}

func TestShortenCustomCodeSuccess(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	item, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com", ShortCode: "mine1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if item.ShortCode != "mine1" {
		t.Fatalf("expected custom code, got %s", item.ShortCode)
	}
}

func TestShortenInvalidURL(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")

	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "::::"}); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestNormalizeURLBranches(t *testing.T) {
	if _, err := normalizeURL("http://"); err == nil {
		t.Fatalf("expected error for missing host")
	}
	if _, err := normalizeURL("ftp://example.com"); err == nil {
		t.Fatalf("expected error for unsupported scheme")
	}
}

func TestIsValidCodeInvalidChar(t *testing.T) {
	if isValidCode("bad$") {
		t.Fatalf("expected invalid code for special char")
	}
}

func TestShortenSaveError(t *testing.T) {
	svc := NewShortenerService(failingSaveRepo{}, "http://base")
	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com"}); !errors.Is(err, ErrStorage) {
		t.Fatalf("expected ErrStorage, got %v", err)
	}
}

func TestShortenExistsError(t *testing.T) {
	svc := NewShortenerService(failingExistsRepo{}, "http://base")
	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com"}); !errors.Is(err, ErrStorage) {
		t.Fatalf("expected ErrStorage, got %v", err)
	}
}

func TestShortenInvalidCode(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")

	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com", ShortCode: "a"}); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("expected ErrInvalidCode, got %v", err)
	}
}

func TestGetMissingCode(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")

	if _, err := svc.Get(context.Background(), ""); !errors.Is(err, ErrMissingShortCode) {
		t.Fatalf("expected ErrMissingShortCode, got %v", err)
	}
}

func TestGetStorageError(t *testing.T) {
	svc := NewShortenerService(getErrorRepo{}, "http://base")
	if _, err := svc.Get(context.Background(), "code"); !errors.Is(err, ErrStorage) {
		t.Fatalf("expected ErrStorage, got %v", err)
	}
}

func TestRedirectNotFound(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")

	if _, err := svc.Redirect(context.Background(), "none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRedirectIncrementError(t *testing.T) {
	repo := incrErrorRepo{item: model.ShortURL{ShortCode: "code", OriginalURL: "https://example.com", Status: "A"}}
	svc := NewShortenerService(repo, "http://base")
	if _, err := svc.Redirect(context.Background(), "code"); !errors.Is(err, ErrStorage) {
		t.Fatalf("expected ErrStorage, got %v", err)
	}
}

func TestDeleteNotFound(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	if _, err := svc.Delete(context.Background(), "none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRedirectIncrement(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	item, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com", ShortCode: "x1234"})
	if err != nil {
		t.Fatalf("shorten failed: %v", err)
	}

	out, err := svc.Redirect(context.Background(), item.ShortCode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.CallCount != 1 {
		t.Fatalf("expected call count 1, got %d", out.CallCount)
	}
}

func TestRedirectDeleted(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	item := model.ShortURL{ShortCode: "dead", OriginalURL: "https://example.com", Status: "D"}
	_ = repo.Save(context.Background(), item)

	if _, err := svc.Redirect(context.Background(), "dead"); !errors.Is(err, ErrDeleted) {
		t.Fatalf("expected ErrDeleted, got %v", err)
	}
}

func TestUpdateInvalidURL(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	seed := model.ShortURL{ShortCode: "u1234", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)

	if _, err := svc.Update(context.Background(), "u1234", "::::"); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}
}

func TestInfoNotFound(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	if _, err := svc.Info(context.Background(), "none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestInfoUsesCustomHTTPClient(t *testing.T) {
	repo := repository.NewMapRepository()
	client := &http.Client{Transport: fakeTransport{status: 204}}
	svc := NewShortenerService(repo, "http://base", WithHTTPClient(client), WithCodeGenerator(stubGenerator{code: "i1234"}))
	seed := model.ShortURL{ShortCode: "i1234", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)

	info, err := svc.Info(context.Background(), "i1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.Target.Reachable || info.Target.StatusCode != 204 {
		t.Fatalf("unexpected target status %+v", info.Target)
	}
	if !strings.Contains(info.FullURL, "i1") {
		t.Fatalf("full url missing code: %s", info.FullURL)
	}
}

func TestGenerateUniqueCodeFails(t *testing.T) {
	repo := alwaysExistsRepo{}
	svc := NewShortenerService(repo, "http://base", WithCodeGenerator(stubGenerator{code: "dup1"}))

	if _, err := svc.Shorten(context.Background(), ShortenInput{URL: "https://example.com"}); !errors.Is(err, ErrGenerateFailed) {
		t.Fatalf("expected ErrGenerateFailed, got %v", err)
	}
}

func TestDeleteSuccess(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	seed := model.ShortURL{ShortCode: "del1", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)
	item, err := svc.Delete(context.Background(), "del1")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if item.Status != "D" {
		t.Fatalf("expected status D, got %s", item.Status)
	}
}

func TestUpdateSuccess(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	seed := model.ShortURL{ShortCode: "upd1", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)
	item, err := svc.Update(context.Background(), "upd1", "https://golang.org")
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if item.OriginalURL != "https://golang.org" || item.Status != "A" {
		t.Fatalf("unexpected item %+v", item)
	}
}

func TestUpdateRestoresActive(t *testing.T) {
	repo := repository.NewMapRepository()
	svc := NewShortenerService(repo, "http://base")
	seed := model.ShortURL{ShortCode: "upd2", OriginalURL: "https://example.com", Status: "D", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)
	item, err := svc.Update(context.Background(), "upd2", "https://go.dev")
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if item.Status != "A" {
		t.Fatalf("expected status A, got %s", item.Status)
	}
}

func TestInfoUnreachable(t *testing.T) {
	repo := repository.NewMapRepository()
	client := &http.Client{Transport: fakeTransport{err: errors.New("boom")}}
	svc := NewShortenerService(repo, "http://base", WithHTTPClient(client))
	seed := model.ShortURL{ShortCode: "inf1", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), seed)

	info, err := svc.Info(context.Background(), "inf1")
	if err != nil {
		t.Fatalf("info failed: %v", err)
	}
	if info.Target.Reachable {
		t.Fatalf("expected unreachable target")
	}
}

func TestNetDialerDialContext(t *testing.T) {
	d := &netDialer{Timeout: time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if _, err := d.DialContext(ctx, "tcp", "localhost:0"); err == nil {
		t.Fatalf("expected dial error")
	}
}

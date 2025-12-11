package service

import (
	"context"
	"errors"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"mondayshortener/model"
	"mondayshortener/repository"
)

var (
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidCode      = errors.New("invalid short code")
	ErrCodeExists       = errors.New("short code already exists")
	ErrGenerateFailed   = errors.New("failed to generate short code")
	ErrNotFound         = errors.New("not found")
	ErrDeleted          = errors.New("short url is disabled")
	ErrStorage          = errors.New("storage error")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrMissingShortCode = errors.New("missing short code")
)

type ShortenerService struct {
	repo       repository.ShortURLRepository
	baseURL    string
	codeLength int
	maxTries   int
	codeGen    CodeGenerator
	client     *http.Client
}

type CodeGenerator interface {
	Generate(n int) string
}

type RandGenerator struct{}

func (RandGenerator) Generate(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(letters[rand.Intn(len(letters))])
	}
	return b.String()
}

type ShortenInput struct {
	URL       string
	ShortCode string
}

type TargetStatus struct {
	StatusCode int  `json:"status_code"`
	Reachable  bool `json:"reachable"`
}

type InfoResult struct {
	ShortURL model.ShortURL `json:"short_url"`
	Target   TargetStatus   `json:"target_status"`
	FullURL  string         `json:"short_url_full"`
}

type Option func(*ShortenerService)

func WithCodeLength(n int) Option {
	return func(s *ShortenerService) { s.codeLength = n }
}

func WithMaxTries(n int) Option {
	return func(s *ShortenerService) { s.maxTries = n }
}

func WithHTTPClient(c *http.Client) Option {
	return func(s *ShortenerService) { s.client = c }
}

func WithCodeGenerator(g CodeGenerator) Option {
	return func(s *ShortenerService) { s.codeGen = g }
}

func NewShortenerService(repo repository.ShortURLRepository, baseURL string, opts ...Option) *ShortenerService {
	svc := &ShortenerService{
		repo:       repo,
		baseURL:    strings.TrimRight(baseURL, "/"),
		codeLength: 6,
		maxTries:   5,
		codeGen:    RandGenerator{},
		client: &http.Client{
			Timeout: 3 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&netDialer{
					Timeout: 2 * time.Second,
				}).DialContext,
			},
		},
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

// Shorten creates a short link with optional custom code.
func (s *ShortenerService) Shorten(ctx context.Context, in ShortenInput) (*model.ShortURL, error) {
	validURL, err := normalizeURL(in.URL)
	if err != nil {
		return nil, ErrInvalidURL
	}

	shortCode := in.ShortCode
	if shortCode != "" && !isValidCode(shortCode) {
		return nil, ErrInvalidCode
	}

	if shortCode != "" {
		exists, err := s.repo.Exists(ctx, shortCode)
		if err != nil {
			return nil, ErrStorage
		}
		if exists {
			return nil, ErrCodeExists
		}
	} else {
		shortCode, err = s.generateUniqueCode(ctx)
		if err != nil {
			return nil, err
		}
	}

	item := model.ShortURL{
		OriginalURL: validURL,
		ShortCode:   shortCode,
		CreatedAt:   time.Now().UTC(),
		Status:      "A",
		CallCount:   0,
	}
	if err := s.repo.Save(ctx, item); err != nil {
		return nil, ErrStorage
	}
	return &item, nil
}

func (s *ShortenerService) Get(ctx context.Context, code string) (*model.ShortURL, error) {
	if code == "" {
		return nil, ErrMissingShortCode
	}
	item, err := s.repo.Get(ctx, code)
	if err != nil {
		return nil, ErrStorage
	}
	if item == nil {
		return nil, ErrNotFound
	}
	return item, nil
}

func (s *ShortenerService) Redirect(ctx context.Context, code string) (*model.ShortURL, error) {
	item, err := s.Get(ctx, code)
	if err != nil {
		return nil, err
	}
	if item.Status == "D" {
		return nil, ErrDeleted
	}
	if err := s.repo.IncrementCall(ctx, code); err != nil {
		return nil, ErrStorage
	}
	item.CallCount++
	return item, nil
}

func (s *ShortenerService) Info(ctx context.Context, code string) (*InfoResult, error) {
	item, err := s.Get(ctx, code)
	if err != nil {
		return nil, err
	}
	statusCode, reachable := s.checkURLStatus(item.OriginalURL)
	return &InfoResult{
		ShortURL: *item,
		Target: TargetStatus{
			StatusCode: statusCode,
			Reachable:  reachable,
		},
		FullURL: s.baseURL + "/" + item.ShortCode,
	}, nil
}

func (s *ShortenerService) Update(ctx context.Context, code, url string) (*model.ShortURL, error) {
	item, err := s.Get(ctx, code)
	if err != nil {
		return nil, err
	}
	validURL, err := normalizeURL(url)
	if err != nil {
		return nil, ErrInvalidURL
	}
	item.OriginalURL = validURL
	item.Status = "A"
	if err := s.repo.Save(ctx, *item); err != nil {
		return nil, ErrStorage
	}
	return item, nil
}

func (s *ShortenerService) Delete(ctx context.Context, code string) (*model.ShortURL, error) {
	item, err := s.Get(ctx, code)
	if err != nil {
		return nil, err
	}
	item.Status = "D"
	if err := s.repo.Save(ctx, *item); err != nil {
		return nil, ErrStorage
	}
	return item, nil
}

func (s *ShortenerService) generateUniqueCode(ctx context.Context) (string, error) {
	for i := 0; i < s.maxTries; i++ {
		code := s.codeGen.Generate(s.codeLength)
		exists, err := s.repo.Exists(ctx, code)
		if err != nil {
			return "", ErrStorage
		}
		if !exists {
			return code, nil
		}
	}
	return "", ErrGenerateFailed
}

func (s *ShortenerService) checkURLStatus(target string) (int, bool) {
	resp, err := s.client.Head(target)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	return resp.StatusCode, true
}

func normalizeURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "" {
		parsed.Scheme = "http"
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("unsupported scheme")
	}
	if parsed.Host == "" {
		return "", errors.New("missing host")
	}
	return parsed.String(), nil
}

func isValidCode(code string) bool {
	if len(code) < 4 || len(code) > 32 {
		return false
	}
	for _, r := range code {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

type netDialer struct {
	Timeout time.Duration
}

func (d *netDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	var nd net.Dialer
	nd.Timeout = d.Timeout
	return nd.DialContext(ctx, network, address)
}

func (s *ShortenerService) BaseURL() string {
	return s.baseURL
}

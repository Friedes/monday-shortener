package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"mondayshortener/model"
)

func TestRedisRepositoryCRUD(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mr.Close()

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	repo := NewRedisRepository(client)
	ctx := context.Background()

	item := model.ShortURL{ShortCode: "r1", OriginalURL: "https://example.com", Status: "A", CreatedAt: time.Now(), CallCount: 0}
	if err := repo.Save(ctx, item); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	exists, err := repo.Exists(ctx, "r1")
	if err != nil || !exists {
		t.Fatalf("expected exists true, err=%v", err)
	}

	got, err := repo.Get(ctx, "r1")
	if err != nil || got == nil || got.ShortCode != item.ShortCode {
		t.Fatalf("unexpected get: %+v err=%v", got, err)
	}

	if err := repo.IncrementCall(ctx, "r1"); err != nil {
		t.Fatalf("increment failed: %v", err)
	}
	got2, _ := repo.Get(ctx, "r1")
	if got2.CallCount != 1 {
		t.Fatalf("expected call count 1, got %d", got2.CallCount)
	}

	existsMissing, err := repo.Exists(ctx, "none")
	if err != nil {
		t.Fatalf("exists missing err: %v", err)
	}
	if existsMissing {
		t.Fatalf("expected missing code to be false")
	}
	missing, err := repo.Get(ctx, "none")
	if err != nil || missing != nil {
		t.Fatalf("expected nil missing, err=%v", err)
	}
	if err := repo.IncrementCall(ctx, "none"); err != nil {
		t.Fatalf("increment missing should create key, got err %v", err)
	}

	mr.HSet("shorturl:bad", "created_at", "bad", "short_code", "bad", "original_url", "https://example.com", "status", "A", "call_count", "0")
	if _, err := repo.Get(ctx, "bad"); err == nil {
		t.Fatalf("expected parse error for bad created_at")
	}
}

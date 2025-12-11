package repository

import (
	"context"
	"testing"

	"mondayshortener/model"
)

func TestMapRepositorySaveGetExistsIncrement(t *testing.T) {
	repo := NewMapRepository()
	item := model.ShortURL{ShortCode: "code1", OriginalURL: "https://example.com"}

	if err := repo.Save(context.Background(), item); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	exists, _ := repo.Exists(context.Background(), "code1")
	if !exists {
		t.Fatalf("expected exists true")
	}
	got, _ := repo.Get(context.Background(), "code1")
	if got == nil || got.ShortCode != item.ShortCode {
		t.Fatalf("unexpected get result: %+v", got)
	}
	if got == &item {
		t.Fatalf("expected copy, got same pointer")
	}
	if err := repo.IncrementCall(context.Background(), "code1"); err != nil {
		t.Fatalf("increment failed: %v", err)
	}
	updated, _ := repo.Get(context.Background(), "code1")
	if updated.CallCount != 1 {
		t.Fatalf("expected call count 1, got %d", updated.CallCount)
	}

	if err := repo.IncrementCall(context.Background(), "missing"); err == nil {
		t.Fatalf("expected error on missing code")
	}

	missing, err := repo.Get(context.Background(), "missing2")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil for missing get")
	}
}

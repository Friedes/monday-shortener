package repository

import (
	"context"

	"mondayshortener/model"
)

type ShortURLRepository interface {
	Save(ctx context.Context, item model.ShortURL) error
	Get(ctx context.Context, code string) (*model.ShortURL, error)
	Exists(ctx context.Context, code string) (bool, error)
	IncrementCall(ctx context.Context, code string) error
}

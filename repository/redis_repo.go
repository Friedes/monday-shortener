package repository

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"mondayshortener/model"
)

type RedisRepository struct {
	client *redis.Client
	prefix string
}

func NewRedisRepository(client *redis.Client) *RedisRepository {
	return &RedisRepository{
		client: client,
		prefix: "shorturl:",
	}
}

func (r *RedisRepository) Save(ctx context.Context, item model.ShortURL) error {
	_, err := r.client.HSet(ctx, r.dataKey(item.ShortCode), map[string]any{
		"original_url": item.OriginalURL,
		"short_code":   item.ShortCode,
		"created_at":   item.CreatedAt.Format(time.RFC3339Nano),
		"status":       item.Status,
		"call_count":   item.CallCount,
	}).Result()
	return err
}

func (r *RedisRepository) Get(ctx context.Context, code string) (*model.ShortURL, error) {
	values, err := r.client.HGetAll(ctx, r.dataKey(code)).Result()
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, nil
	}
	createdAt, err := time.Parse(time.RFC3339Nano, values["created_at"])
	if err != nil {
		return nil, err
	}
	callCount, _ := parseInt64(values["call_count"])
	return &model.ShortURL{
		OriginalURL: values["original_url"],
		ShortCode:   values["short_code"],
		CreatedAt:   createdAt,
		Status:      values["status"],
		CallCount:   callCount,
	}, nil
}

func (r *RedisRepository) Exists(ctx context.Context, code string) (bool, error) {
	count, err := r.client.Exists(ctx, r.dataKey(code)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *RedisRepository) IncrementCall(ctx context.Context, code string) error {
	res, err := r.client.HIncrBy(ctx, r.dataKey(code), "call_count", 1).Result()
	if err != nil {
		return err
	}
	if res <= 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *RedisRepository) dataKey(code string) string {
	return r.prefix + code
}

func parseInt64(val string) (int64, error) {
	return redis.NewStringResult(val, nil).Int64()
}

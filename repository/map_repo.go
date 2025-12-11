package repository

import (
	"context"
	"errors"

	"mondayshortener/model"
)

// MapRepository is a simple in-memory implementation for tests.
type MapRepository struct {
	data map[string]model.ShortURL
}

func NewMapRepository() *MapRepository {
	return &MapRepository{data: make(map[string]model.ShortURL)}
}

func (m *MapRepository) Save(_ context.Context, item model.ShortURL) error {
	m.data[item.ShortCode] = item
	return nil
}

func (m *MapRepository) Get(_ context.Context, code string) (*model.ShortURL, error) {
	item, ok := m.data[code]
	if !ok {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

func (m *MapRepository) Exists(_ context.Context, code string) (bool, error) {
	_, ok := m.data[code]
	return ok, nil
}

func (m *MapRepository) IncrementCall(_ context.Context, code string) error {
	item, ok := m.data[code]
	if !ok {
		return errors.New("not found")
	}
	item.CallCount++
	m.data[code] = item
	return nil
}

package cache

import (
	"context"
)

type InMemoryCache struct {
	data map[string]string
}

func New() *InMemoryCache {
	return &InMemoryCache{data: make(map[string]string)}
}

func (i *InMemoryCache) Get(ctx context.Context, code string) (*string, bool) {
	return nil, false
}

func (i *InMemoryCache) Set(ctx context.Context, code string, url string) {

}

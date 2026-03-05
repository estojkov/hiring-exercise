package cache

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const ttl = 24 * time.Hour

type Cache struct {
	client *redis.Client
}

func New(client *redis.Client) *Cache {
	return &Cache{client: client}
}

func (c *Cache) Get(ctx context.Context, code string) (string, bool) {
	val, err := c.client.Get(ctx, key(code)).Result()
	if err != nil {
		return "", false
	}
	return val, true
}

func (c *Cache) Set(ctx context.Context, code string, longURL string) {
	if err := c.client.Set(ctx, key(code), longURL, ttl).Err(); err != nil {
		log.Printf("cache: failed to set %s: %v", code, err)
	}
}

func key(code string) string {
	return fmt.Sprintf("url:%s", code)
}

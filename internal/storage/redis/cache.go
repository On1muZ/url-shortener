package redis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"shortener/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

type URLCache struct {
	client *redis.Client
	log    *slog.Logger
}

func NewURLCache(addr string, log *slog.Logger) (*URLCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}
	return &URLCache{client: client, log: log}, nil
}

func (c *URLCache) Set(ctx context.Context, shortCode, originalURL string, ttl time.Duration) error {
	c.log.Debug("tried to insert data in redis", slog.String("redis_key", "url:"+shortCode), slog.String("redis_value", originalURL))
	return c.client.Set(ctx, "url:"+shortCode, originalURL, ttl).Err()
}

func (c *URLCache) Get(ctx context.Context, shortCode string) (string, error) {
	val, err := c.client.Get(ctx, "url:"+shortCode).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", domain.ErrCacheMiss
		}
		return "", err
	}
	c.log.Debug("got info from redis", slog.String("redis_key", "url:"+shortCode), slog.String("redis_value", val))
	return val, nil
}

func (c *URLCache) IsPopular(ctx context.Context, shortCode string) (bool, error) {
	key := "rate:" + shortCode
	count, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		c.client.Expire(ctx, key, time.Minute)
	}
	c.log.Debug("got short code popularity from redis", slog.String("redis_key", "rate:"+shortCode), slog.Int64("redis_popularity", count))
	if count >= 5 {
		c.client.Del(ctx, key)
		return true, nil
	}
	return false, nil
}

func (c *URLCache) Close() error {
	return c.client.Close()
}

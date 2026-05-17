package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// New abre conexão e faz ping pra fail-fast. Sem cluster por enquanto.
func New(ctx context.Context, url string) (*redis.Client, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	c := redis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := c.Ping(pingCtx).Err(); err != nil {
		return nil, err
	}
	return c, nil
}

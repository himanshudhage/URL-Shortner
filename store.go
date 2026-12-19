package main

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Store keeps code -> long URL in Redis.
type Store struct {
	rdb *redis.Client
}

// NewStore connects using a Redis URL, e.g. redis://default:pass@host:port
// (use rediss:// for TLS).
func NewStore(url string) (*Store, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	return &Store{rdb: redis.NewClient(opt)}, nil
}

func (s *Store) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.rdb.Ping(ctx).Err()
}

// Get returns the long URL for code. found is false if the code doesn't
// exist; err is non-nil only when Redis itself failed.
func (s *Store) Get(code string) (long string, found bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	long, err = s.rdb.Get(ctx, "url:"+code).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return long, true, nil
}

// Add saves the URL under code. It returns false if the code is taken.
// A ttl of 0 means the link never expires; otherwise Redis deletes the key
// after ttl, and Get then reports it as not found.
func (s *Store) Add(code, long string, ttl time.Duration) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.rdb.SetNX(ctx, "url:"+code, long, ttl).Result()
}

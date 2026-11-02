package dao

import (
	"context"
	"time"
)

func (d *Dao) RedisSet(ctx context.Context, key, value string, ttl time.Duration) error {
	return d.redis.Set(ctx, key, value, ttl).Err()
}

func (d *Dao) RedisGet(ctx context.Context, key string) (string, error) {
	return d.redis.Get(ctx, key).Result()
}

func (d *Dao) RedisDel(ctx context.Context, key string) error {
	return d.redis.Del(ctx, key).Err()
}

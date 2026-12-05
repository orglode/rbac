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

// RedisGetDel 原子取值并删除（用 Lua 实现，不依赖 Redis 6.2 的 GETDEL 命令）
func (d *Dao) RedisGetDel(ctx context.Context, key string) (string, error) {
	return d.redis.Eval(ctx,
		`local v = redis.call('GET', KEYS[1]); if v then redis.call('DEL', KEYS[1]) end; return v`,
		[]string{key}).Text()
}

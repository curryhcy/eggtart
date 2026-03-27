package utils

import (
	"context"
	"encoding/json"
	"time"

	"eggtart-backend/pkg/database"

	"github.com/redis/go-redis/v9"
)

const OneWeekTTL = 7 * 24 * time.Hour

// RedisGetJSON 从 Redis 读取 JSON 并反序列化，返回是否命中。
func RedisGetJSON(ctx context.Context, key string, dst any) (bool, error) {
	rdb := database.GetRedis()
	if rdb == nil {
		return false, nil
	}
	val, err := rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return false, nil
		}
		return false, err
	}
	if err := json.Unmarshal([]byte(val), dst); err != nil {
		return false, err
	}
	return true, nil
}

// RedisSetJSON 将对象序列化后写入 Redis。
func RedisSetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	rdb := database.GetRedis()
	if rdb == nil {
		return nil
	}
	if ttl <= 0 {
		ttl = OneWeekTTL
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return rdb.Set(ctx, key, string(b), ttl).Err()
}

// RedisDel 删除 Redis key。
func RedisDel(ctx context.Context, key string) error {
	rdb := database.GetRedis()
	if rdb == nil {
		return nil
	}
	return rdb.Del(ctx, key).Err()
}

// RedisGetOrLoadJSON 先查 Redis，未命中时执行 loader 并回填缓存。
func RedisGetOrLoadJSON[T any](ctx context.Context, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error) {
	var out T
	if hit, err := RedisGetJSON(ctx, key, &out); err == nil && hit {
		return out, nil
	}

	loaded, err := loader(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	_ = RedisSetJSON(ctx, key, loaded, ttl)
	return loaded, nil
}

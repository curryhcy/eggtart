package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"eggtart-backend/pkg/config"

	"github.com/redis/go-redis/v9"
)

var (
	RDB     *redis.Client
	CronRDB *redis.Client
)

// InitRedis 初始化 Redis 连接
func InitRedis(cfg *config.Config) error {
	var err error

	RDB, err = newRedisClient(cfg.Redis)
	if err != nil {
		return err
	}

	CronRDB, err = newRedisClient(cfg.CronRedis)
	if err != nil {
		return err
	}

	log.Println("Redis connected successfully")
	return nil
}

//nolint:mnd
func newRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     20,
		MinIdleConns: 5,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis (%s db=%d): %w", client.Options().Addr, cfg.DB, err)
	}

	return client, nil
}

// GetRedis 获取 Redis 实例
func GetRedis() *redis.Client {
	return RDB
}

// GetCronRedis 获取 CronRedis 实例
func GetCronRedis() *redis.Client {
	return CronRDB
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() error {
	if RDB != nil {
		if err := RDB.Close(); err != nil {
			return err
		}
	}
	if CronRDB != nil {
		if err := CronRDB.Close(); err != nil {
			return err
		}
	}
	return nil
}

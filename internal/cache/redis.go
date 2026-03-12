package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bigxxby/mkk-luna/internal/config"
)

// Cache — интерфейс кеширования для unit-тестирования
type Cache interface {
	Set(ctx context.Context, key string, value interface{}) error
	Get(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
	DeleteByPattern(ctx context.Context, pattern string) error
	Exists(ctx context.Context, key string) (bool, error)
}

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisCache(cfg config.RedisConfig) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Successfully connected to Redis")

	return &RedisCache{
		client: client,
		ttl:    cfg.CacheTTLDuration(),
	}, nil
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}

// Set сохраняет значение в кеш с TTL
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache value: %w", err)
	}
	return c.client.Set(ctx, key, data, c.ttl).Err()
}

// Get получает значение из кеша
func (c *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// Delete удаляет значение из кеша
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// DeleteByPattern удаляет все ключи по паттерну
func (c *RedisCache) DeleteByPattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}
	return iter.Err()
}

// Exists проверяет, существует ли ключ
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	result, err := c.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

// Client возвращает нативный клиент Redis для rate limiting и пр.
func (c *RedisCache) Client() *redis.Client {
	return c.client
}

// Ключи кеширования
func TaskListCacheKey(teamID uint64, status string, assigneeID uint64, priority string, page, pageSize int) string {
	return fmt.Sprintf("tasks:team:%d:status:%s:assignee:%d:priority:%s:page:%d:size:%d",
		teamID, status, assigneeID, priority, page, pageSize)
}

func TaskCacheKey(taskID uint64) string {
	return fmt.Sprintf("task:%d", taskID)
}

func TeamTasksPattern(teamID uint64) string {
	return fmt.Sprintf("tasks:team:%d:*", teamID)
}

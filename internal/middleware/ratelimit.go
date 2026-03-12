package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimitMiddleware — ограничение количества запросов на пользователя
// Использует Redis sliding window
func RateLimitMiddleware(redisClient *redis.Client, requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Определяем ключ: авторизованный пользователь или IP
		var key string
		if userID, exists := c.Get(UserIDKey); exists {
			key = fmt.Sprintf("ratelimit:user:%v", userID)
		} else {
			key = fmt.Sprintf("ratelimit:ip:%s", c.ClientIP())
		}

		ctx := context.Background()
		now := time.Now().UnixNano()
		windowStart := now - int64(time.Minute)

		pipe := redisClient.Pipeline()

		// Удаляем старые записи за пределами окна
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))

		// Добавляем текущий запрос
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})

		// Считаем количество запросов в окне
		countCmd := pipe.ZCard(ctx, key)

		// Устанавливаем TTL на ключ
		pipe.Expire(ctx, key, time.Minute)

		_, err := pipe.Exec(ctx)
		if err != nil {
			// Если Redis недоступен, пропускаем запрос
			c.Next()
			return
		}

		count := countCmd.Val()
		if count > int64(requestsPerMinute) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate limit exceeded",
				"retry_after": "60s",
			})
			return
		}

		// Добавляем заголовки с информацией о лимите
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", int64(requestsPerMinute)-count))

		c.Next()
	}
}

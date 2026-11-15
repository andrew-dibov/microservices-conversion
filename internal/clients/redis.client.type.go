package clients

import (
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client    *redis.Client
	RecordTTL time.Duration
}

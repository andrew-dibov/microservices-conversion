package configs

import (
	"microservices-conversion/internal/modules"
	"time"
)

func NewAppConfig() AppConfig {
	return AppConfig{
		App: App{
			Name: modules.GetStringEnv("APP_NAME", "microservices-conversion"),

			Prod: modules.GetBooleanEnv("APP_PROD", false),
			Port: modules.GetStringEnv("APP_PORT", "50053"),

			KeepaliveTime:    modules.GetDurationEnv("APP_KEEPALIVE_TIME", 5*time.Second),
			KeepaliveTimeout: modules.GetDurationEnv("APP_KEEPALIVE_TIMEOUT", 5*time.Second),

			ShutdownTimeout: modules.GetDurationEnv("APP_SHUTDOWN_TIMEOUT", 5*time.Second),
		},

		CurrencyService: CurrencyService{
			Address: modules.GetStringEnv("CURRENCY_ADDRESS", "localhost:50052"),
			Timeout: modules.GetDurationEnv("CURRENCY_TIMEOUT", 5*time.Second),
		},

		RedisClient: RedisClient{
			Address: modules.GetStringEnv("REDIS_ADDRESS", "localhost:6379"),

			Database: modules.GetIntegerEnv("REDIS_DATABASE", 0),
			Password: modules.GetStringEnv("REDIS_PASSWORD", ""),

			Retries: RedisRetries{
				MaxRetries:      modules.GetIntegerEnv("REDIS_MAX_RETRIES", 3),
				MinRetryBackoff: modules.GetDurationEnv("REDIS_MIN_RETRY_BACKOFF", 1*time.Second),
				MaxRetryBackoff: modules.GetDurationEnv("REDIS_MAX_RETRY_BACKOFF", 3*time.Second),
			},

			Timeouts: RedisTimeouts{
				RecordTTL: modules.GetDurationEnv("REDIS_RECORD_TTL", 5*time.Minute),

				GetTimeout: modules.GetDurationEnv("REDIS_GET_TIMEOUT", 2*time.Second),
				SetTimeout: modules.GetDurationEnv("REDIS_SET_TIMEOUT", 2*time.Second),
			},
		},

		KafkaProducer: KafkaProducer{
			Topic:   modules.GetStringEnv("KAFKA_TOPIC", "conversion"),
			Brokers: modules.GetStringEnv("KAFKA_BROKERS", "localhost:29092"),

			Config: KafkaConfig{
				BatchSize:         modules.GetIntegerEnv("KAFKA_BATCH_SIZE", 10),
				Partitions:        modules.GetIntegerEnv("KAFKA_PARTITIONS", 1),
				MaxAttempts:       modules.GetIntegerEnv("KAFKA_MAX_ATTEMPTS", 3),
				ReplicationFactor: modules.GetIntegerEnv("KAFKA_REPLICATION_FACTOR", 1),
			},

			Timeouts: KafkaTimeouts{
				BatchTimeout: modules.GetDurationEnv("KAFKA_BATCH_TIMEOUT", 1*time.Second),
				WriteTimeout: modules.GetDurationEnv("KAFKA_WRITE_TIMEOUT", 2*time.Second),

				PushTimeout:  modules.GetDurationEnv("KAFKA_PUSH_TIMEOUT", 2*time.Second),
				CheckTimeout: modules.GetDurationEnv("KAFKA_CHECK_TIMEOUT", 10*time.Second),
			},
		},
	}
}

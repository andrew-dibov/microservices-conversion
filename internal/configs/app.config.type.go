package configs

import "time"

type AppConfig struct {
	App App

	CurrencyService CurrencyService
	RedisClient     RedisClient
	KafkaProducer   KafkaProducer
}

/* --- --- --- */

type App struct {
	Name string

	Prod bool
	Port string

	KeepaliveTime    time.Duration
	KeepaliveTimeout time.Duration

	ShutdownTimeout time.Duration
}

/* --- --- --- */

type CurrencyService struct {
	Address string
	Timeout time.Duration
}

/* --- --- --- */

type RedisClient struct {
	Address string

	Database int
	Password string

	Retries  RedisRetries
	Timeouts RedisTimeouts
}

type RedisRetries struct {
	MaxRetries      int
	MinRetryBackoff time.Duration
	MaxRetryBackoff time.Duration
}

type RedisTimeouts struct {
	RecordTTL time.Duration

	GetTimeout time.Duration
	SetTimeout time.Duration
}

/* --- --- --- */

type KafkaProducer struct {
	Topic   string
	Brokers string

	Config   KafkaConfig
	Timeouts KafkaTimeouts
}

type KafkaConfig struct {
	BatchSize         int
	Partitions        int
	MaxAttempts       int
	ReplicationFactor int
}

type KafkaTimeouts struct {
	PushTimeout  time.Duration
	WriteTimeout time.Duration
	BatchTimeout time.Duration
	CheckTimeout time.Duration
}

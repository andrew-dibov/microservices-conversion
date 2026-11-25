package servers

import (
	"microservices-conversion/internal/clients"
	"microservices-conversion/internal/configs"
	"microservices-conversion/internal/loggers"
	"microservices-conversion/internal/producers"
	"microservices-conversion/pkg/api/conversion"
)

type AppServer struct {
	conversion.UnimplementedConversionServer
	appConfig      *configs.AppConfig
	appLogger      *loggers.AppLogger
	currencyClient *clients.CurrencyClient
	redisClient    *clients.RedisClient
	kafkaProducer  *producers.KafkaProducer
}

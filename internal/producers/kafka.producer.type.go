package producers

import (
	"microservices-conversion/internal/loggers"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	appLogger   *loggers.AppLogger
	kafkaWriter *kafka.Writer
}

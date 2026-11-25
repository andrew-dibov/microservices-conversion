package producers

import (
	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	kafkaWriter *kafka.Writer
}

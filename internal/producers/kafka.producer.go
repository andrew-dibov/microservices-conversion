package producers

import (
	"fmt"
	"microservices-conversion/internal/configs"
	"microservices-conversion/internal/loggers"

	"github.com/segmentio/kafka-go"
)

func NewKafkaProducer(appConfig *configs.AppConfig, appLogger *loggers.AppLogger) (*KafkaProducer, error) {
	if err := checkTopic(appConfig.KafkaProducer.Brokers, appConfig.KafkaProducer.Topic); err != nil {
		return nil, fmt.Errorf("checkTopic failed : %w", err)
	}

	kafkaWriter := &kafka.Writer{
		Addr:  kafka.TCP(appConfig.KafkaProducer.Brokers),
		Topic: appConfig.KafkaProducer.Topic,

		Balancer: &kafka.LeastBytes{},

		Async:        appConfig.KafkaProducer.Config.Async,
		BatchTimeout: appConfig.KafkaProducer.Config.BatchTimeout,
	}

	return &KafkaProducer{
		appLogger:   appLogger,
		kafkaWriter: kafkaWriter,
	}, nil
}

/* --- --- --- */

func checkTopic(brokers string, topic string) error {
	connection, err := kafka.Dial("tcp", brokers)
	if err != nil {
		return fmt.Errorf("checkTopic failed to dial : %w", err)
	}
	defer connection.Close()

	/* --- --- --- */

	partitions, err := connection.ReadPartitions(topic)
	if err == nil && len(partitions) > 0 {
		return nil
	}

	topicConfig := kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	}

	if connection.CreateTopics(topicConfig) != nil {
		return fmt.Errorf("checkTopic failed to create : %w", err)
	}

	return nil
}

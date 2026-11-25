package producers

import (
	"context"
	"errors"
	"fmt"
	"microservices-conversion/internal/configs"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
)

func NewKafkaProducer(appConfig *configs.AppConfig) (*KafkaProducer, error) {
	brokers := strings.Split(appConfig.KafkaProducer.Brokers, ",")
	for broker := range brokers {
		brokers[broker] = strings.TrimSpace(brokers[broker])
	}

	if err := check(brokers, appConfig.KafkaProducer.Topic, appConfig.KafkaProducer.Config.Partitions, appConfig.KafkaProducer.Config.ReplicationFactor, appConfig.KafkaProducer.Timeouts.CheckTimeout); err != nil {
		return nil, fmt.Errorf("KafkaProducer check failed : %w", err)
	}

	kafkaWriter := &kafka.Writer{
		Async: false,

		Addr:  kafka.TCP(brokers...),
		Topic: appConfig.KafkaProducer.Topic,

		RequiredAcks: kafka.RequireAll,
		Balancer:     &kafka.LeastBytes{},

		BatchSize:   appConfig.KafkaProducer.Config.BatchSize,
		MaxAttempts: appConfig.KafkaProducer.Config.MaxAttempts,

		WriteTimeout: appConfig.KafkaProducer.Timeouts.WriteTimeout,
		BatchTimeout: appConfig.KafkaProducer.Timeouts.BatchTimeout,
	}

	return &KafkaProducer{
		kafkaWriter: kafkaWriter,
	}, nil
}

/* --- --- --- */

func check(brokers []string, topic string, partitions int, replicationFactor int, checkTimeout time.Duration) error {
	client := &kafka.Client{Addr: kafka.TCP(brokers...)}

	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()

	/* --- --- --- */

	if metadata, err := client.Metadata(ctx, &kafka.MetadataRequest{Topics: []string{topic}}); err == nil {
		for _, top := range metadata.Topics {
			if top.Name == topic && top.Error == nil && len(top.Partitions) > 0 {
				return nil
			}
		}
	}

	/* --- --- --- */

	response, err := client.CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Topics: []kafka.TopicConfig{{
			Topic:             topic,
			NumPartitions:     partitions,
			ReplicationFactor: replicationFactor,
		}},
	})

	if err != nil {
		return fmt.Errorf("check failed to create : %w", err)
	}

	if topicErr := response.Errors[topic]; topicErr != nil {
		if errors.Is(topicErr, kafka.TopicAlreadyExists) {
			return nil
		}
		return fmt.Errorf("check failed to create %q : %w", topic, topicErr)
	}

	/* --- --- --- */

	return nil
}

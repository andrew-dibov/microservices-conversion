package producers

import (
	"context"
	"fmt"
	"microservices-conversion/internal/modules"
	"microservices-conversion/pkg/api/conversion"

	"github.com/segmentio/kafka-go"
	"google.golang.org/protobuf/encoding/protojson"
)

func (producer *KafkaProducer) Close() error {
	return producer.kafkaWriter.Close()
}

/* --- --- --- */

func (producer *KafkaProducer) Send(ctx context.Context, event *conversion.ConvertResponse) error {
	value, err := protojson.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal convert response : %w", err)
	}

	message := kafka.Message{
		Key:   fmt.Appendf(nil, "%s:%s", event.FromCurrency, event.ToCurrency),
		Value: value,
	}

	/* --- --- --- */

	if reqID := modules.GetID(ctx); reqID != "" {
		message.Headers = append(message.Headers, kafka.Header{
			Key:   "x-request-id",
			Value: []byte(reqID),
		})
	}

	/* --- --- --- */

	if err := producer.kafkaWriter.WriteMessages(ctx, message); err != nil {
		return fmt.Errorf("failed to write message : %w", err)
	}

	return nil
}

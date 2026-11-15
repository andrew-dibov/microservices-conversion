package producers

import (
	"context"
	"fmt"
	"microservices-conversion/pkg/api/conversion"

	"google.golang.org/protobuf/encoding/protojson"
)

func (producer *KafkaProducer) Close() error {
	return producer.kafkaWriter.Close()
}

/* --- --- --- */

func Send(ctx context.Context, record *conversion.ConvertResponse) error {
	data, err := protojson.Marshal(record)
	if err != nil {
		return fmt.Errorf("Send failed to marshal : %w", err)
	}

	// msg := kafka.Message{

	// }
}

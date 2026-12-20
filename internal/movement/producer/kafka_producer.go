package producer

import (
	"context"
	"encoding/json"

	"museum/internal/models"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		AllowAutoTopicCreation: true,
	}

	return &KafkaProducer{
		writer: writer,
	}
}

func (producer *KafkaProducer) SendLocationChanged(ctx context.Context, itemID uint64, storageID uint64) error {
	event := models.LocationEvent{
		ItemID:    itemID,
		StorageID: storageID,
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return producer.writer.WriteMessages(ctx, kafka.Message{
		Value: data,
	})
}

package locationconsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"museum/internal/models"

	"github.com/segmentio/kafka-go"
)

func (consumer *LocationConsumer) Consume(ctx context.Context) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           consumer.kafkaBrokers,
		GroupID:           "catalog_service_group",
		Topic:             consumer.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			slog.Error("ошибка чтения из kafka", "error", err.Error())
			time.Sleep(time.Second)
			continue
		}

		var event models.LocationEvent
		err = json.Unmarshal(msg.Value, &event)
		if err != nil {
			slog.Error("ошибка разбора json из kafka", "error", err.Error())
			continue
		}

		err = consumer.locationProcessor.Handle(ctx, &event)
		if err != nil {
			slog.Error("ошибка обработки события из kafka", "error", err.Error())
		}
	}
}

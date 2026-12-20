package locationconsumer

import (
	"context"

	"museum/internal/models"
)

type locationProcessor interface {
	Handle(ctx context.Context, event *models.LocationEvent) error
}

type LocationConsumer struct {
	locationProcessor locationProcessor
	kafkaBrokers      []string
	topicName         string
}

func NewLocationConsumer(locationProcessor locationProcessor, kafkaBrokers []string, topicName string) *LocationConsumer {
	return &LocationConsumer{
		locationProcessor: locationProcessor,
		kafkaBrokers:      kafkaBrokers,
		topicName:         topicName,
	}
}

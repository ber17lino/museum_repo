package bootstrap

import (
	"fmt"

	"museum/config"
	locationconsumer "museum/internal/consumer/location_consumer"
	locationprocessor "museum/internal/services/processors/location_processor"
)

func InitLocationConsumer(cfg *config.Config, locationProcessor *locationprocessor.LocationProcessor) *locationconsumer.LocationConsumer {
	kafkaBrokers := []string{fmt.Sprintf("%s:%d", cfg.Kafka.Host, cfg.Kafka.Port)}
	return locationconsumer.NewLocationConsumer(locationProcessor, kafkaBrokers, cfg.Kafka.LocationChangedTopic)
}

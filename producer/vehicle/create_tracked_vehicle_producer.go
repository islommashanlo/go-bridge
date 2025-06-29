package vehicle

import (
	"fmt"
	"go-bridge/producer"
	"go-bridge/registry"
)

// TrackerProducer wraps the generic KafkaProducer and knows the correct topic name.
// Use Send(msg) to push JSON coming from WebSocket to Kafka.
type TrackerProducer struct {
	topic string
	prod  producer.Producer
}

// NewTrackerProducer builds a producer for `<namespace>_create_tracked_vehicle` (or the plain suffix).
func NewTrackerProducer(prod producer.Producer, namespace string) *TrackerProducer {
	topic := "create_tracked_vehicle"
	if namespace != "" {
		topic = fmt.Sprintf("%s_%s", namespace, topic)
	}
	registry.RegisterProducer("create_tracked_vehicle")
	return &TrackerProducer{topic: topic, prod: prod}
}

func (tp *TrackerProducer) Send(msg []byte) error {
	return tp.prod.Send(tp.topic, nil, msg)
}

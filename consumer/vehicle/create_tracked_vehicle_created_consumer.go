package vehicle

import (
	"encoding/json"
	"fmt"
	"go-bridge/consumer" // generic consumer package
	"go-bridge/registry"
	"log"
)

// NewVehicleCreatedConsumer returns a Kafka consumer that listens for
// `<namespace>_create_tracked_vehicle_created` (or the plain suffix when the
// namespace is empty). When a message arrives, it extracts permalink, vin and
// year, make, model fields and forwards a trimmed JSON to the provided broadcast function.
func NewVehicleCreatedConsumer(brokers []string, groupID, namespace string, broadcast func([]byte)) *consumer.KafkaConsumer {
	topicSuffix := "create_tracked_vehicle_created"
	if namespace != "" {
		topicSuffix = fmt.Sprintf("%s_%s", namespace, topicSuffix)
	}

	registry.RegisterConsumer(topicSuffix)

	handler := func(msg []byte) {
		var raw map[string]interface{}
		if err := json.Unmarshal(msg, &raw); err != nil {
			log.Printf("vehicle-consumer: invalid payload: %v", err)
			return
		}
		filtered := map[string]interface{}{}
		if v, ok := raw["permalink"]; ok {
			filtered["permalink"] = v
		}
		if v, ok := raw["vin"]; ok {
			filtered["vin"] = v
		}
		if v, ok := raw["year"]; ok {
			filtered["year"] = v
		}
		if v, ok := raw["make"]; ok {
			filtered["make"] = v
		}
		if v, ok := raw["model"]; ok {
			filtered["model"] = v
		}
		if len(filtered) == 0 {
			return
		}
		out, err := json.Marshal(filtered)
		if err != nil {
			log.Printf("vehicle-consumer: marshal error: %v", err)
			return
		}
		log.Printf("[topic:%s] vehicle-created event: %s", topicSuffix, string(out))
		broadcast(out)
	}

	return consumer.NewKafkaConsumer(brokers, groupID, []string{topicSuffix}, handler)
}

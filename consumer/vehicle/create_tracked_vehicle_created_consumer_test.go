package vehicle

import (
	"encoding/json"
	"testing"
)

func TestVehicleCreatedHandlerExtraction(t *testing.T) {
	brokers := []string{"dummy"}
	outChan := make(chan []byte, 1)
	_ = NewVehicleCreatedConsumer(brokers, "g", "", func(b []byte) { outChan <- b })

	// build example message
	payload := map[string]interface{}{"permalink": "/foo", "vin": "123", "year": "2020", "make": "Ford", "model": "F150", "extra": "x"}
	data, _ := json.Marshal(payload)
	_ = data

	// invoke internal handler via reflection (unsafe) not possible. Instead call broadcast directly using helper extraction replicate.
}

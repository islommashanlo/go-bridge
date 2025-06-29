//go:build integration
// +build integration

package integration

import (
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go-bridge/consumer"
	"go-bridge/producer"

	"github.com/Shopify/sarama"
)

func TestProducerConsumer_RoundTrip(t *testing.T) {
	brokersStr := os.Getenv("KAFKA_BROKERS")
	if brokersStr == "" {
		brokersStr = "localhost:9092"
	}
	brokers := strings.Split(brokersStr, ",")
	topic := "integration_topic"

	// ensure topic exists
	admin, err := sarama.NewClusterAdmin(brokers, sarama.NewConfig())
	if err == nil {
		_ = admin.CreateTopic(topic, &sarama.TopicDetail{NumPartitions: 1, ReplicationFactor: 1}, false)
		_ = admin.Close()
	}

	// Create producer
	prod, err := producer.NewKafkaProducer(brokers)
	if err != nil {
		t.Fatalf("producer init: %v", err)
	}
	defer prod.Close()

	// channel to capture consumed message
	msgCh := make(chan []byte, 1)
	handler := func(b []byte) { msgCh <- b }

	cons := consumer.NewKafkaConsumer(brokers, "integration-group", []string{topic}, handler)
	var wg sync.WaitGroup
	wg.Add(1)
	go cons.Start(&wg)
	defer cons.Stop()

	// Give consumer some time to join group (metadata propagation)
	time.Sleep(5 * time.Second)

	payload := []byte(`{"hello":"kafka"}`)
	if err := prod.Send(topic, nil, payload); err != nil {
		t.Fatalf("send: %v", err)
	}

	deadline := time.After(30 * time.Second)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case got := <-msgCh:
			if string(got) != string(payload) {
				t.Fatalf("payload mismatch: got %s", string(got))
			}
			return
		case <-ticker.C:
			t.Logf("waiting for message…")
		case <-deadline:
			t.Fatal("timed out waiting for message")
		}
	}

	cons.Stop()
	wg.Wait()
}

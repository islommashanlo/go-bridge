package producer

import (
	"log"
	"os"

	"github.com/Shopify/sarama"
)

// Producer defines minimal publish behaviour (for mocks).
type Producer interface {
	Send(topic string, key, value []byte) error
}

// KafkaProducer provides a convenient wrapper around Sarama SyncProducer.
type KafkaProducer struct {
	sp sarama.SyncProducer
}

// NewKafkaProducer connects to the broker list and returns a producer instance.
func NewKafkaProducer(brokers []string) (*KafkaProducer, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_8_0_0
	cfg.Producer.Return.Successes = true
	cfg.Producer.Retry.Max = 5

	sp, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	return &KafkaProducer{sp: sp}, nil
}

// NewKafkaProducerFromClient creates a producer sharing an existing Sarama client.
func NewKafkaProducerFromClient(client sarama.Client) (*KafkaProducer, error) {
	sp, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		return nil, err
	}
	return &KafkaProducer{sp: sp}, nil
}

// Send publishes the given value to the topic. Key may be nil.
func (kp *KafkaProducer) Send(topic string, key, value []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(value),
	}
	if key != nil {
		msg.Key = sarama.ByteEncoder(key)
	}

	partition, offset, err := kp.sp.SendMessage(msg)
	if err != nil {
		return err
	}
	if os.Getenv("DEBUG_KAFKA_PRODUCER") == "1" {
		log.Printf("producer: sent to %s partition=%d offset=%d", topic, partition, offset)
	}
	_ = partition
	_ = offset
	return nil
}

// Close shuts down the underlying producer.
func (kp *KafkaProducer) Close() error {
	return kp.sp.Close()
}

package consumer

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Shopify/sarama"
)

// MessageHandler defines a callback that receives raw message bytes consumed from the broker.
type MessageHandler func([]byte)

// KafkaConsumer wraps a Sarama consumer group and invokes a handler for every consumed message.
type KafkaConsumer struct {
	brokers []string
	group   string
	topics  []string

	handler MessageHandler

	ctx    context.Context
	cancel context.CancelFunc

	client sarama.Client
}

// NewKafkaConsumer constructs a new KafkaConsumer instance.
func NewKafkaConsumer(brokers []string, group string, topics []string, handler MessageHandler) *KafkaConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	return &KafkaConsumer{
		brokers: brokers,
		group:   group,
		topics:  topics,
		handler: handler,
		ctx:     ctx,
		cancel:  cancel,
	}
}

// NewKafkaConsumerFromClient allows reusing an existing Sarama client.
func NewKafkaConsumerFromClient(client sarama.Client, group string, topics []string, handler MessageHandler) *KafkaConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	return &KafkaConsumer{
		group:   group,
		topics:  topics,
		handler: handler,
		ctx:     ctx,
		cancel:  cancel,
		client:  client,
	}
}

// Start begins consuming messages in the current goroutine and blocks until Stop is called.
func (kc *KafkaConsumer) Start(wg *sync.WaitGroup) {
	if wg != nil {
		defer wg.Done()
	}

	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRange
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	var consumerGroup sarama.ConsumerGroup
	var err error
	for {
		if kc.client != nil {
			consumerGroup, err = sarama.NewConsumerGroupFromClient(kc.group, kc.client)
		} else {
			consumerGroup, err = sarama.NewConsumerGroup(kc.brokers, kc.group, config)
		}
		if err != nil {
			log.Printf("Kafka consumer: unable to connect to brokers (%v). Retrying in 5s…", err)
			time.Sleep(5 * time.Second)
			continue
		}
		break
	}
	defer consumerGroup.Close()

	handler := &kafkaConsumerGroupHandler{
		handler: kc.handler,
		ready:   make(chan bool),
	}

	for {
		if err := consumerGroup.Consume(kc.ctx, kc.topics, handler); err != nil {
			log.Printf("Error from consumer: %v", err)
			time.Sleep(time.Second)
		}
		// Exit if context is cancelled.
		if kc.ctx.Err() != nil {
			return
		}
		// Re-create ready channel because the handler closes it after every session.
		handler.ready = make(chan bool)
	}
}

// Stop requests a graceful shutdown of the consumer.
func (kc *KafkaConsumer) Stop() {
	kc.cancel()
}

type kafkaConsumerGroupHandler struct {
	handler MessageHandler
	ready   chan bool
}

func (h *kafkaConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	close(h.ready)
	return nil
}

func (h *kafkaConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *kafkaConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		h.handler(message.Value)
		session.MarkMessage(message, "")
	}
	return nil
}

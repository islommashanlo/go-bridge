package consumer

import (
	"context"
	"testing"

	"github.com/Shopify/sarama"
)

// stubClaim implements sarama.ConsumerGroupClaim with a prefilled messages chan.
type stubClaim struct {
	msgChan chan *sarama.ConsumerMessage
}

func (s *stubClaim) Topic() string                            { return "topic" }
func (s *stubClaim) Partition() int32                         { return 0 }
func (s *stubClaim) InitialOffset() int64                     { return 0 }
func (s *stubClaim) HighWaterMarkOffset() int64               { return 0 }
func (s *stubClaim) Messages() <-chan *sarama.ConsumerMessage { return s.msgChan }

// stubSession implements sarama.ConsumerGroupSession with no-ops
type stubSession struct{}

func (s stubSession) Context() context.Context                                               { return context.TODO() }
func (stubSession) MarkOffset(topic string, partition int32, offset int64, metadata string)  {}
func (stubSession) ResetOffset(topic string, partition int32, offset int64, metadata string) {}
func (stubSession) MarkMessage(*sarama.ConsumerMessage, string)                              {}
func (stubSession) MarkPartitionOffset(string, int32, int64, string)                         {}
func (stubSession) Commit()                                                                  {}
func (stubSession) MemberID() string                                                         { return "m" }
func (stubSession) GenerationID() int32                                                      { return 1 }
func (stubSession) Claims() map[string][]int32                                               { return nil }

func TestHandlerInvoked(t *testing.T) {
	payload := []byte("hello")
	called := make(chan []byte, 1)
	h := &kafkaConsumerGroupHandler{
		handler: func(b []byte) { called <- b },
		ready:   make(chan bool),
	}

	msgChan := make(chan *sarama.ConsumerMessage, 1)
	msgChan <- &sarama.ConsumerMessage{Value: payload}
	close(msgChan)
	claim := &stubClaim{msgChan: msgChan}

	if err := h.ConsumeClaim(stubSession{}, claim); err != nil {
		t.Fatalf("ConsumeClaim returned error: %v", err)
	}

	select {
	case got := <-called:
		if string(got) != string(payload) {
			t.Fatalf("expected %s got %s", payload, got)
		}
	default:
		t.Fatalf("handler not invoked")
	}
}

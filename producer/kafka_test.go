package producer

import (
	"testing"

	"github.com/Shopify/sarama"
	"github.com/Shopify/sarama/mocks"
)

func TestKafkaProducer_Send(t *testing.T) {
	cfg := sarama.NewConfig()
	mp := mocks.NewSyncProducer(t, cfg)
	defer mp.Close()

	mp.ExpectSendMessageAndSucceed()

	kp := &KafkaProducer{sp: mp}
	if err := kp.Send("topic", nil, []byte("hi")); err != nil {
		t.Fatalf("send err %v", err)
	}

	if err := mp.Close(); err != nil {
		t.Fatalf("mock close: %v", err)
	}
}

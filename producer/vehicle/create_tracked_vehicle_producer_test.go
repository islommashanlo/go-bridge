package vehicle

import (
	"bytes"
	"testing"
)

// mock producer implements producer.Producer
type mockProd struct {
	topic string
	value []byte
}

func (m *mockProd) Send(topic string, key, value []byte) error {
	m.topic = topic
	m.value = append([]byte(nil), value...)
	return nil
}

func TestTrackerProducer_Send(t *testing.T) {
	mp := &mockProd{}
	tp := NewTrackerProducer(mp, "test")

	msg := []byte(`{"foo":"bar"}`)
	if err := tp.Send(msg); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	wantTopic := "test_create_tracked_vehicle"
	if mp.topic != wantTopic {
		t.Fatalf("expected topic %s, got %s", wantTopic, mp.topic)
	}
	if !bytes.Equal(mp.value, msg) {
		t.Fatalf("payload mismatch")
	}
}

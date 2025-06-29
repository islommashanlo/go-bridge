package registry

import "testing"

func TestRegistry(t *testing.T) {
	RegisterConsumer("foo")
	RegisterProducer("bar")

	if !IsConsumerRegistered("foo") {
		t.Fatalf("consumer 'foo' should be registered")
	}
	if IsConsumerRegistered("bar") {
		t.Fatalf("'bar' should not be consumer")
	}
	if !IsProducerRegistered("bar") {
		t.Fatalf("producer 'bar' should be registered")
	}
}

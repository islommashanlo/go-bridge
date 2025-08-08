package registry

import (
        "fmt"
        "sync"
        "testing"
)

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

// TestRegistryConcurrent ensures the registry can handle concurrent access without races.
func TestRegistryConcurrent(t *testing.T) {
        var wg sync.WaitGroup
        for i := 0; i < 100; i++ {
                wg.Add(1)
                go func(i int) {
                        defer wg.Done()
                        suffix := fmt.Sprintf("s%d", i)
                        RegisterConsumer(suffix)
                        RegisterProducer(suffix)
                        if !IsConsumerRegistered(suffix) {
                                t.Errorf("consumer %s missing", suffix)
                        }
                        if !IsProducerRegistered(suffix) {
                                t.Errorf("producer %s missing", suffix)
                        }
                }(i)
        }
        wg.Wait()
}

package registry

import "sync"

// Registry keeps track of topic suffixes that have concrete handlers.
var (
        consumerTopics = make(map[string]struct{})
        producerTopics = make(map[string]struct{})
        mu            sync.RWMutex
)

func RegisterConsumer(suffix string) {
        mu.Lock()
        consumerTopics[suffix] = struct{}{}
        mu.Unlock()
}

func RegisterProducer(suffix string) {
        mu.Lock()
        producerTopics[suffix] = struct{}{}
        mu.Unlock()
}

func IsConsumerRegistered(suffix string) bool {
        mu.RLock()
        _, ok := consumerTopics[suffix]
        mu.RUnlock()
        return ok
}

func IsProducerRegistered(suffix string) bool {
        mu.RLock()
        _, ok := producerTopics[suffix]
        mu.RUnlock()
        return ok
}

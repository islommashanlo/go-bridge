package registry

// Registry keeps track of topic suffixes that have concrete handlers.
var (
	consumerTopics = make(map[string]struct{})
	producerTopics = make(map[string]struct{})
)

func RegisterConsumer(suffix string) {
	consumerTopics[suffix] = struct{}{}
}

func RegisterProducer(suffix string) {
	producerTopics[suffix] = struct{}{}
}

func IsConsumerRegistered(suffix string) bool {
	_, ok := consumerTopics[suffix]
	return ok
}

func IsProducerRegistered(suffix string) bool {
	_, ok := producerTopics[suffix]
	return ok
}

# Generic Consumer/Producer Examples

## Your consumers and producers can handle ANY topic with ANY JSON structure!

### Example 1: Vehicle Events
```json
{
  "permalink": "tesla-model-y-2023",
  "user_id": "user123",
  "action": "view_vehicle",
  "timestamp": 1703123456789
}
```

### Example 2: User Events
```json
{
  "user_id": "user456",
  "event_type": "login",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "session_id": "sess_abc123"
}
```

### Example 3: Analytics Events
```json
{
  "event": "page_view",
  "page": "/vehicles/tesla-model-y",
  "referrer": "https://google.com",
  "utm_source": "google",
  "utm_campaign": "tesla_campaign"
}
```

### Example 4: Custom Business Events
```json
{
  "order_id": "ord_789",
  "customer_id": "cust_123",
  "items": [
    {"product_id": "prod_456", "quantity": 2},
    {"product_id": "prod_789", "quantity": 1}
  ],
  "total_amount": 299.99,
  "currency": "USD"
}
```

## How the Generic Code Handles These

### Consumer (consumer/kafka.go)
```go
// This function receives ANY JSON as raw bytes
func (h *kafkaConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for message := range claim.Messages() {
        h.handler(message.Value)  // <- Raw bytes, no parsing!
        session.MarkMessage(message, "")
    }
    return nil
}
```

### Producer (producer/kafka.go)
```go
// This function sends ANY JSON to ANY topic
func (kp *KafkaProducer) Send(topic string, key, value []byte) error {
    msg := &sarama.ProducerMessage{
        Topic: topic,                    // <- Any topic name
        Value: sarama.ByteEncoder(value), // <- Any JSON structure
    }
    // ...
}
```

## Real-World Usage Examples

### 1. Multiple Topics
```go
// Consumer for vehicle events
vehicleConsumer := consumer.NewKafkaConsumer(
    brokers, 
    "vehicle-group", 
    []string{"vehicle_events"}, 
    func(msg []byte) {
        // Handle vehicle events
    },
)

// Consumer for user events  
userConsumer := consumer.NewKafkaConsumer(
    brokers,
    "user-group", 
    []string{"user_events"},
    func(msg []byte) {
        // Handle user events
    },
)

// Consumer for analytics
analyticsConsumer := consumer.NewKafkaConsumer(
    brokers,
    "analytics-group",
    []string{"analytics_events"},
    func(msg []byte) {
        // Handle analytics events
    },
)
```

### 2. Any JSON Structure
```go
// Producer can send any JSON to any topic
producer := producer.NewKafkaProducer(brokers)

// Send vehicle event
vehicleEvent := `{"permalink":"tesla-model-y","user_id":"user123"}`
producer.Send("vehicle_events", nil, []byte(vehicleEvent))

// Send user event
userEvent := `{"user_id":"user456","event_type":"login"}`
producer.Send("user_events", nil, []byte(userEvent))

// Send analytics event
analyticsEvent := `{"event":"page_view","page":"/vehicles"}`
producer.Send("analytics_events", nil, []byte(analyticsEvent))
```

## Key Benefits

1. **🎯 Schema Agnostic**: No predefined schemas or validation
2. **📊 Topic Flexible**: Can work with any topic name
3. **🔄 Future Proof**: New event types don't require code changes
4. **⚡ Performance**: No JSON parsing overhead in the bridge
5. **🔧 Simple**: Raw bytes in, raw bytes out

## The Bridge's Role

The bridge acts as a **generic message broker**:
- **WebSocket → Kafka**: Any JSON from frontend goes to any topic
- **Kafka → WebSocket**: Any JSON from any topic goes to all frontend clients

No processing, no filtering, no validation - just pure message routing! 🚀 
# WebSocket Event Flow Example

## Scenario: User views a vehicle with permalink

### 1. Frontend Sends Event

```javascript
// Frontend sends vehicle view event
const event = {
  permalink: "blahblahblah",
  user_id: "user123",
  action: "view_vehicle",
  timestamp: 1703123456789,
  metadata: {
    source: "web",
    session_id: "sess_abc123"
  }
};

ws.send(JSON.stringify(event));
```

### 2. WebSocket → Kafka (Producer)

**Raw message sent to Kafka:**
```json
{
  "permalink": "blahblahblah",
  "user_id": "user123", 
  "action": "view_vehicle",
  "timestamp": 1703123456789,
  "metadata": {
    "source": "web",
    "session_id": "sess_abc123"
  }
}
```

**Kafka Topic:** `raw_topic` (or whatever `KAFKA_TOPIC` is set to)

### 3. Other Services Process Event

Other services in your system can consume this event:

```go
// Example: Analytics service
func handleVehicleView(msg []byte) {
    var event struct {
        Permalink string `json:"permalink"`
        UserID    string `json:"user_id"`
        Action    string `json:"action"`
    }
    
    json.Unmarshal(msg, &event)
    
    // Process the vehicle view
    analytics.TrackVehicleView(event.Permalink, event.UserID)
}
```

### 4. Kafka → WebSocket (Consumer)

The same event gets consumed and broadcast back:

**Log output:**
```
[topic:raw_topic] consumed: {"permalink":"blahblahblah","user_id":"user123","action":"view_vehicle","timestamp":1703123456789,"metadata":{"source":"web","session_id":"sess_abc123"}}
```

**Broadcasted to all WebSocket clients**

### 5. Frontend Receives Event

```javascript
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log("Received broadcast:", data);
  
  // Could be the same event or a processed version
  if (data.permalink === "blahblahblah") {
    // Update UI, show notifications, etc.
    updateVehicleViewCount(data);
  }
};
```

## Key Points

1. **Raw JSON**: No processing/filtering - raw JSON goes to Kafka
2. **Same Topic**: Producer and consumer use the same topic
3. **Broadcast**: All connected WebSocket clients receive the message
4. **Real-time**: Immediate propagation through the system
5. **Generic**: Works with any JSON structure, not just permalinks

## Environment Variables

```bash
KAFKA_TOPIC=raw_topic          # Topic for all events
KAFKA_BROKERS=kafka:9092       # Kafka cluster
KAFKA_GROUP_ID=go-bridge-group # Consumer group
``` 
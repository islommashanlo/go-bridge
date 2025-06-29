# Go Kafka->WebSocket Bridge

[![CI](https://github.com/your-org/go-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/your-org/go-bridge/actions/workflows/ci.yml)

This project streams Kafka messages to WebSocket clients.

## Run locally with Docker Compose

```bash
# build images & start zookeeper, kafka & bridge
docker compose up --build
```

The bridge listens on `ws://localhost:8080/ws`.

### Publish test data

```bash
# open another terminal
# send a generic raw message
kafkacat -b localhost:9092 -t raw_topic -P <<< '{"hello":"world"}'

# domain-specific event (topic test_create_tracked_vehicle_created)
kafkacat -b localhost:9092 -t test_create_tracked_vehicle_created -P <<< '{"permalink":"/foo","vin":"123","year":"2021","make":"Audi","model":"A4"}'
```

### Read from WebSocket

```bash
npx wscat -c ws://localhost:8080/ws
# or in browser console
#   let ws=new WebSocket("ws://localhost:8080/ws");
#   ws.onmessage=e=>console.log(e.data);
```

You should see the messages you just produced. 

## JWT authentication

All WebSocket clients must present a valid JWT signed with the HMAC secret set in `JWT_SECRET`.

You can send the token in either way:

1. HTTP header (recommended)
   ```bash
   wscat -H "Authorization: Bearer $TOKEN" -c ws://localhost:8080/ws
   ```

2. Query-string (useful for browsers)
   ```javascript
   const ws = new WebSocket(`ws://localhost:8080/ws?token=${token}`);
   ```

When running docker-compose a default secret `devsecret` is configured.  You can create a test token:

```bash
npm i -g jsonwebtoken-cli  # or use any jwt tool
jwt sign --secret devsecret '{"sub":"alice"}'
```

Then connect:
```bash
wscat -H "Authorization: Bearer <token>" -c ws://localhost:8080/ws
```

## Production image

A minimal, statically-linked container is produced by the multi-stage Dockerfile.  Publish your own registry tag:

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t ghcr.io/<user>/go-bridge:latest --push .
```

The resulting image is ~15 MB and contains **only** the binary and glibc libraries from distroless. 

### Produce messages programmatically

A helper wrapper (`producer/kafka.go`) is provided for server-side code that needs to publish records:

```go
import "go-bridge/producer"

prod, _ := producer.NewKafkaProducer([]string{"localhost:9092"})
_ = prod.Send("raw_topic", nil, []byte(`{"hello":"producer"}`))
prod.Close()
```

### Domain specific consumer

The bridge now also listens to `NAMESPACE_create_tracked_vehicle` (in addition to `_created`). The payload is trimmed to `permalink`, `vin`, `year`, `make` and `model` and broadcast like before. 

## WebSocket → Kafka (publish)

The bridge exposes a **write** path for the `create_tracked_vehicle` event.

1. Every WebSocket message the client sends is forwarded to the topic:
   * `<NAMESPACE>_create_tracked_vehicle`
2. A small domain helper (`producer/vehicle/create_tracked_vehicle_producer.go`) enforces the topic name and registers the suffix in the global registry.
3. If you add a new event, create a similar file under `producer/<domain>/...` and register it via `registry.RegisterProducer("<suffix>")`—otherwise the build will fail when you try to wire it in `main.go`.

Example (browser):
```js
const ws = new WebSocket("wss://bridge.your-domain/ws?token=" + jwt);
ws.onopen = () => {
  ws.send(JSON.stringify({
    permalink: "/foo",
    vin: "123",
    year: 2021,
    make: "Tesla",
    model: "Model Y"
  }));
};
```

The bridge logs the partition/offset once the broker acks the record.

## Event-to-file contract

Each Kafka event your platform cares about **must** have a dedicated Go file that registers itself with the `registry` package:

```go
func init() {
    registry.RegisterConsumer("some_topic_suffix")
}
```

or, for producers:

```go
registry.RegisterProducer("some_topic_suffix")
```

At startup you can assert that every topic you intend to use is registered—preventing silent mis-spells in environment variables.  (See `registry/registry.go`.)

## Local development

A `.env`-style file (`dev.env`) is checked into the repo with sane defaults for Docker Compose:

```env
KAFKA_BROKERS=kafka:9092
KAFKA_TOPIC=raw_topic
KAFKA_GROUP_ID=bridge-group
KAFKA_TOPIC_NAMESPACE=test
PORT=8080
JWT_SECRET=devsecret
```

`docker-compose.yml` loads it automatically via:
```yaml
env_file:
  - dev.env
```
Feel free to tweak any value before running `docker compose up`.


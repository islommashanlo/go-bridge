## Go Kafka->WebSocket Bridge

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

A minimal, statically-linked container is produced by the multi-stage Containerfile. Build and publish your own registry tag:

```bash
# Build for local testing
make podman-prod

# Build multi-architecture image
make podman-multiarch

# Push to registry (set REGISTRY env var)
REGISTRY=ghcr.io/yourusername make podman-push
```

The resulting image is ~15 MB and contains **only** the binary and glibc libraries from distroless.

### Production Deployment

For production deployment, you can use:

```bash
# Build and run locally
podman build -f Containerfile -t go-bridge:prod .
podman run -p 8080:8080 --env-file prod.env go-bridge:prod

# Or use Kubernetes with Podman-generated images
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/deployment.yaml
``` 

### Produce messages programmatically

A helper wrapper (`producer/kafka.go`) is provided for server-side code that needs to publish records:

```go
import "go-bridge/producer"

prod, _ := producer.NewKafkaProducer([]string{"localhost:9092"})
_ = prod.Send("raw_topic", nil, []byte(`{"hello":"producer"}`))
prod.Close()
```

### Generic Kafka Consumer

The bridge uses a generic Kafka consumer that can listen to any topic. The consumer simply forwards all messages from the configured topic to connected WebSocket clients without any domain-specific processing. 

## WebSocket → Kafka (publish)

The bridge exposes a **write** path for any topic.

1. Every WebSocket message the client sends is forwarded to the configured topic
2. The bridge uses a generic Kafka producer that can send messages to any topic
3. No domain-specific code is required - the bridge is completely generic

Example (browser):
```js
const ws = new WebSocket("wss://bridge.your-domain/ws?token=" + jwt);
ws.onopen = () => {
  ws.send(JSON.stringify({
    message: "Hello from WebSocket",
    timestamp: Date.now()
  }));
};
```

The bridge logs the partition/offset once the broker acks the record.

## Event-to-file contract

The bridge is now completely generic and doesn't require any domain-specific registrations. The `registry` package is available for future use if you need to add domain-specific validation or tracking.

If you want to add domain-specific processing in the future, you can:

1. Create domain-specific consumers in `consumer/<domain>/`
2. Create domain-specific producers in `producer/<domain>/`
3. Register them with the registry package for validation

But for most use cases, the generic consumer and producer should be sufficient.

## Local development

A `.env`-style file (`dev.env`) is checked into the repo with sane defaults for Podman Compose:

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
Feel free to tweak any value before running `podman-compose up`.

## Podman Setup

This project uses Podman for local development. You can run the setup script to configure Podman:

```bash
./setup-podman.sh
```

Or manually install the required tools:

```bash
# Install Podman (if not already installed)
# macOS: brew install podman
# Linux: Follow instructions at https://podman.io/getting-started/installation

# Install podman-compose
pip install podman-compose
# or
pip3 install podman-compose
```

### Available Makefile targets for Podman:

- `make up` - Start the services
- `make down` - Stop the services
- `make podman-tests` - Run integration tests
- `make podman-clean` - Clean up containers and images
- `make podman-logs` - View logs
- `make podman-ps` - List running containers

### Migration from Docker

If you were previously using Docker, the main differences are:

1. **Commands**: Use `podman` instead of `docker`, `podman-compose` instead of `docker compose`
2. **Files**: Use `podman-compose.yml` and `podman-compose-test.yml` (or the original Docker Compose files)
3. **Makefile**: All targets now use Podman commands
4. **Setup**: Run `./setup-podman.sh` to configure your environment

The functionality remains the same - only the container runtime has changed.

### Production Files

- `Containerfile` - Podman-optimized container build file
- `prod.env.example` - Template for production environment variables
- `k8s/` - Kubernetes deployment examples
- `Makefile` - Updated with production build targets

### Available Production Makefile Targets

- `make podman-prod` - Build production image locally
- `make podman-multiarch` - Build multi-architecture image
- `make podman-push` - Push to registry (set REGISTRY env var)

## CI/CD Workflows

The project includes GitHub Actions workflows for:

- **CI** (`ci.yml`): Linting, vetting, and Podman build testing
- **Integration Tests** (`test.yml`): Full integration tests with Podman Compose
- **Release** (`release.yml`): Build and push images to GitHub Container Registry

## Deployment

### Quick Deploy
```bash
# Development
make deploy-dev

# Production  
make deploy-prod

# Run tests
make deploy-test

# Check status
make deploy-status
```

### Detailed Options
See [DEPLOYMENT.md](DEPLOYMENT.md) for comprehensive deployment options including:

- **Development**: Podman Compose for local development
- **Production**: Simple Podman containers or systemd services
- **Reverse Proxy**: Nginx configuration with SSL
- **Monitoring**: Health checks and logging

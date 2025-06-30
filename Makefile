APP_NAME := bridge

.PHONY: build
build:
	go build -trimpath -o $(APP_NAME) .

.PHONY: vet
vet:
	go vet ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: test
test:
	go test ./...

.PHONY: podman
# Build podman image with tag go-bridge:local
	podman build -t go-bridge:local .

.PHONY: podman-prod
podman-prod:
# Build production image with Containerfile
	podman build -f Containerfile -t go-bridge:prod .

.PHONY: podman-multiarch
podman-multiarch:
# Build multi-architecture image for production
	podman buildx build --platform linux/amd64,linux/arm64 -t go-bridge:latest -f Containerfile .

.PHONY: podman-push
podman-push:
# Push image to registry (set REGISTRY env var)
	podman tag go-bridge:latest $(REGISTRY)/go-bridge:latest
	podman push $(REGISTRY)/go-bridge:latest

.PHONY: podman-tests
podman-tests:
	podman-compose -f podman-compose-test.yml up --build --exit-code-from tests tests

.PHONY: up
up:
	podman-compose up --build -d

.PHONY: down
down:
	podman-compose down

.PHONY: podman-clean
podman-clean:
	podman-compose down --volumes --remove-orphans
	podman system prune -f

.PHONY: podman-logs
podman-logs:
	podman-compose logs -f

.PHONY: podman-ps
podman-ps:
	podman-compose ps

.PHONY: deploy-dev
deploy-dev:
	./scripts/deploy.sh dev

.PHONY: deploy-prod
deploy-prod:
	./scripts/deploy.sh prod

.PHONY: deploy-test
deploy-test:
	./scripts/deploy.sh test

.PHONY: deploy-cleanup
deploy-cleanup:
	./scripts/deploy.sh cleanup

.PHONY: deploy-status
deploy-status:
	./scripts/deploy.sh status 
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

.PHONY: docker
# Build docker image with tag go-bridge:local
	docker build -t go-bridge:local .

.PHONY: docker-tests
docker-tests:
	docker compose -f docker-compose-test.yml up --build --exit-code-from tests tests

.PHONY: up
up:
	docker compose up --build -d

.PHONY: down
down:
	docker compose down 
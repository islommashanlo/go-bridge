#############################
# Builder stage
#############################
FROM golang:1.24.5-alpine AS builder

WORKDIR /src

# Copy go module files first to leverage podman cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the whole source
COPY . ./

# Build the statically-linked binary
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -o /bridge .

#############################
# Runner stage
#############################
FROM gcr.io/distroless/base-debian11:nonroot AS runner

COPY --from=builder /bridge /bridge

EXPOSE 8080

ENV PORT=8080

USER nonroot:nonroot

ENTRYPOINT ["/bridge"] 
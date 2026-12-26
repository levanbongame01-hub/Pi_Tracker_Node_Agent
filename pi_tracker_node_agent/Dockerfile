# Build the Agent as a static Linux binary.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/pi-node-agent ./cmd/agent

# Minimal non-root runtime; no Docker socket or host filesystem is mounted.
FROM scratch
COPY --from=build /out/pi-node-agent /pi-node-agent
USER 65532:65532
ENTRYPOINT ["/pi-node-agent"]

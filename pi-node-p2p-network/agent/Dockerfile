FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY agent.go .
RUN go mod init pinode-agent && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o agent agent.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/agent /usr/local/bin/agent
VOLUME ["/data"]
EXPOSE 31499
CMD ["agent"]

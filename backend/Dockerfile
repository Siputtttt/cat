# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server main.go

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -S appgroup \
  && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/server ./server
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/data ./data

RUN mkdir -p /app/uploads/questions && chown -R appuser:appgroup /app/uploads

USER appuser

EXPOSE 8080

CMD ["./server"]

FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /talos-api ./apps/talos-api

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata && \
    adduser -D -u 1001 appuser

WORKDIR /app

COPY --from=builder /talos-api .

USER appuser

EXPOSE 8080

CMD ["./talos-api"]

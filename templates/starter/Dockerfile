FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /arandu-agent .

FROM alpine:3.20
RUN apk --no-cache add ca-certificates && \
    adduser -D -u 1001 appuser
WORKDIR /app
COPY --from=builder /arandu-agent .
COPY pack/ ./pack/
COPY arandu.yaml .
RUN chown -R appuser:appuser /app
USER appuser
EXPOSE 8081
CMD ["./arandu-agent"]

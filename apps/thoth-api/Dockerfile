FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.work* ./
COPY apps/thoth-api/go.mod apps/thoth-api/go.sum apps/thoth-api/
COPY go-libs/ go-libs/

RUN cd apps/thoth-api && go mod download

COPY . .

RUN cd apps/thoth-api && CGO_ENABLED=0 go build -o /thoth-api .

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata && \
    adduser -D -u 1001 appuser

WORKDIR /app

COPY --from=builder /thoth-api .

USER appuser

EXPOSE 8080

CMD ["./thoth-api"]

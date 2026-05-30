FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go-libs/ go-libs/
COPY go.work .

RUN cd go-libs/maat && go mod download

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/go-libs/ go-libs/
COPY --from=builder /app/go.work .

EXPOSE 8080

CMD ["go", "run", "./go-libs/maat/..."]

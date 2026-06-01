FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.work go.work.sum ./
COPY apps/thoth-agentd/go.mod apps/thoth-agentd/go.sum apps/thoth-agentd/
COPY go-libs/ go-libs/

RUN cd apps/thoth-agentd && go mod download

COPY . .

RUN cd apps/thoth-agentd && CGO_ENABLED=0 go build -o /thoth-agentd .

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /thoth-agentd .

EXPOSE 8081

CMD ["./thoth-agentd"]

FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /thoth-agent .

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /thoth-agent .
COPY pack/ ./pack/
COPY thoth.yaml .
EXPOSE 8081
CMD ["./thoth-agent"]

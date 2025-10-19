FROM golang:1.25.3-alpine3.22 AS builder

WORKDIR /app
COPY . .

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bot ./cmd/botmanager

FROM alpine:3.22

RUN apk add --no-cache tzdata

COPY --from=builder /bot /bot

ENV TZ=Europe/Moscow

CMD ["/bot"]

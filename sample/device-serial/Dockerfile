FROM golang:1.22-alpine AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /device-serial ./cmd/device-serial

FROM alpine:3.20
RUN apk add --no-cache dumb-init
COPY --from=builder /device-serial /device-serial
COPY config/ /res/

EXPOSE 59990
ENTRYPOINT ["/usr/bin/dumb-init", "--"]
CMD ["/device-serial", "-cp=keeper.http://edgex-core-keeper:59890", "--registry", "--confdir=/res"]

FROM golang:1.24-alpine3.22 AS builder

WORKDIR /app

COPY . .

RUN go build -o backzilla cmd/main.go

FROM alpine:3.22

ARG BACKZILLA_CONFIG="/app/config/config.yaml"
ENV BACKZILLA_CONFIG=${BACKZILLA_CONFIG}

WORKDIR /app
RUN mkdir config

COPY --from=builder /app/backzilla /usr/local/bin/backzilla
COPY --from=builder /app/config/config_empty.yaml ${BACKZILLA_CONFIG}

CMD backzilla -config $BACKZILLA_CONFIG
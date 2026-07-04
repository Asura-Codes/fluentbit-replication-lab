FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY producer/ .
RUN go build -o /producer ./cmd/producer

FROM fluent/fluent-bit:5.0.8 AS fluentbit

FROM debian:trixie-slim
RUN apt-get update && apt-get upgrade -y && apt-get install -y --no-install-recommends \
        curl ca-certificates supervisor libyaml-0-2 libcurl4 libsasl2-2 libpq5 && \
    rm -rf /var/lib/apt/lists/* && \
    mkdir -p /var/log/supervisor

COPY --from=fluentbit /fluent-bit /fluent-bit
COPY --from=builder /producer /usr/local/bin/producer
COPY docker/producers/supervisord.conf /etc/supervisor/conf.d/supervisord.conf
COPY docker/producers/configs/ /fluent-bit/etc/configs/

HEALTHCHECK --interval=5s --timeout=3s --start-period=10s --retries=5 \
    CMD curl -sf http://localhost:2020/api/v1/health || exit 1

CMD ["supervisord", "-c", "/etc/supervisor/conf.d/supervisord.conf"]

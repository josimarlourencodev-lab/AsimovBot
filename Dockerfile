FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY internal ./internal
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -o /out/gateway ./cmd/gateway \
 && CGO_ENABLED=0 go build -trimpath -o /out/edge ./cmd/edge \
 && CGO_ENABLED=0 go build -trimpath -o /out/plugin-echo ./cmd/plugin-echo

FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/gateway /app/gateway
COPY --from=build /out/edge /app/edge
COPY --from=build /out/plugin-echo /app/plugins/examples/echo/plugin-echo
COPY plugins /app/plugins
ENV LISTEN=:8080 DATA_DIR=/app/data PLUGIN_DIR=/app/plugins
EXPOSE 8080
CMD ["/app/gateway"]

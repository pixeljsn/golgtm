FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY chaos ./chaos
COPY observability ./observability
COPY scenarios ./scenarios
COPY services ./services
RUN go build -o /out/portkey-gateway ./services/portkey-gateway

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/portkey-gateway /app/portkey-gateway
COPY --from=builder /src/scenarios /app/scenarios
EXPOSE 8080 8081 8082 8083 8084 8085
ENTRYPOINT ["/app/portkey-gateway"]

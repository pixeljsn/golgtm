FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY chaos ./chaos
COPY observability ./observability
COPY scenarios ./scenarios
COPY services ./services
RUN go build -o /out/llm1 ./services/llm1

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/llm1 /app/llm1
COPY --from=builder /src/scenarios /app/scenarios
EXPOSE 8080 8081 8082 8083 8084 8085
ENTRYPOINT ["/app/llm1"]

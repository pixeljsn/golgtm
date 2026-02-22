# GoFaultLine

GoFaultLine is a Go-based microservices observability lab that simulates realistic SRE failure modes.

## Portkey-style simulation services

- `portkey-gateway` (`:8080`) -> `/chat`, `/metrics` (primary + fallback routing)
- `llm1` (`:8081`) -> `/generate`, `/metrics` (primary provider)
- `llm2` (`:8082`) -> `/generate`, `/metrics` (fallback provider)
- `prompt-router` (`:8083`) -> `/route`, `/metrics`
- `policy` (`:8084`) -> `/check`, `/metrics`
- `telemetry-sink` (`:8085`) -> `/ingest`, `/metrics`

Architecture and flow diagram: `docs/ARCHITECTURE.md`.

## Included components

- `observability`: shared structured logging, metrics endpoint rendering, and trace-context propagation helpers.
- `chaos`: runtime scenario loading + latency/error injection.
- `scenarios/scenario-latency.yaml`: starter scenario enabling latency + partial failures.
- `Makefile`: format, build, test, and docker-build targets.
- `services/*/Dockerfile`: container build files for each service.

## Quick start

```bash
make build
go run ./services/telemetry-sink &
go run ./services/prompt-router &
go run ./services/policy &
go run ./services/llm1 &
go run ./services/llm2 &
go run ./services/portkey-gateway &
curl -i localhost:8080/chat
curl -s localhost:8080/metrics
```

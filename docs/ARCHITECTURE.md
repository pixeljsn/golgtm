# GoFaultLine Architecture (Portkey-style Gateway Simulation)

## Request flow

```mermaid
flowchart LR
    U[Client App] --> G[portkey-gateway:8080 /chat]
    G --> P1[llm1:8081 /generate]
    G -. fallback .-> P2[llm2:8082 /generate]
    P1 --> R[prompt-router:8083 /route]
    P2 --> C[policy:8084 /check]
    R --> T[telemetry-sink:8085 /ingest]
    C --> T
    T --> S[(sink:8099 optional endpoint)]
```

## Notes
- `portkey-gateway` tries `llm1` first, then falls back to `llm2` when primary fails.
- Every service calls at least one downstream dependency.
- `/metrics` is available on each service for scrape-based monitoring.
- Trace context is forwarded through `traceparent` headers.
- Chaos config is loaded at runtime by `portkey-gateway` from `scenarios/*.yaml`.

# OPS_S12_05_local-telemetry-stack A local stack to look at the telemetry

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** `scripts/observe.sh` runs `grafana/otel-lgtm` (Collector, Grafana, Tempo, Loki, Prometheus in one container) pinned by the multi-platform index digest `sha256:4985d774…` (the tag `latest` on 2026-12-09), on fixed ports 3000, 4317, 4318; `app.sh --observe` exports `OTEL_EXPORTER_OTLP_ENDPOINT` to the server. [V 2026-12-09, digest read with `docker buildx imagetools inspect`; `bash -n` on both scripts; a Python test checks the pin, ports, and printouts]
- **Not verified:** the stack was never started and no trace was seen: the session has no container daemon. The issue's "Done when" (one trace from the browser through the server, with logs and metrics) is therefore **not met**; it needs a person with docker or podman. The browser side also needs FE_S18_02's `telemetry.endpoint` and the web exporter, which are not built. [U]
- **Differences from the issue:** no `--grafana-port` option (fixed ports); `--observe` sets the server's endpoint only.
- **Risk:** the pin goes stale; bump it with the inspect command above.

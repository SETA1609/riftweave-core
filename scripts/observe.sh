#!/usr/bin/env bash
# A local stack to look at the telemetry: an OpenTelemetry Collector with Grafana, Tempo, Loki, and
# Prometheus in one container (docs/backend/observability.md#local-stack). Development only; no account.
# Needs docker or podman; RIFTWEAVE_ENGINE=docker|podman picks one. Ctrl-C stops it.
# Ports on 127.0.0.1: Grafana 3000, OTLP/HTTP 4318, OTLP/gRPC 4317.
# Usage: ./scripts/observe.sh
set -euo pipefail

# grafana/otel-lgtm:latest as of 2026-12-09, the multi-platform index digest.
image=docker.io/grafana/otel-lgtm:latest@sha256:4985d774edb38c05314eb517b929af7464340d8e025e4aff789d395ca74281f1
name=riftweave-observe

while [[ $# -gt 0 ]]; do
  case $1 in
    -h | --help) sed -n '2,7p' "$0"; exit 0 ;;
    *) echo "observe.sh: unknown argument $1" >&2; exit 2 ;;
  esac
done

engine=${RIFTWEAVE_ENGINE:-}
if [[ -z $engine ]]; then
  for candidate in docker podman; do
    command -v "$candidate" > /dev/null && { engine=$candidate; break; }
  done
fi
[[ -n $engine ]] || { echo "observe.sh: install docker or podman" >&2; exit 1; }
if [[ $engine == podman && $(id -u) != 0 && -z $(awk -F: -v user="$(id -un)" '$1 == user' /etc/subuid 2> /dev/null) ]]; then
  echo "observe.sh: rootless podman needs subordinate ids for $(id -un) in /etc/subuid and /etc/subgid" >&2
  echo "  (sudo usermod --add-subuids 100000-165535 --add-subgids 100000-165535 $(id -un); podman system migrate)" >&2
  exit 1
fi

echo "observe.sh: OTLP/HTTP endpoint: export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318" >&2
echo "observe.sh: Grafana: http://localhost:3000 (user admin, password admin)" >&2
echo "observe.sh: or run the app with it: ./scripts/app.sh --observe" >&2
terminal=()
[[ -t 0 && -t 1 ]] && terminal=(-it)
exec "$engine" run --rm "${terminal[@]}" --name "$name" \
  -p 127.0.0.1:3000:3000 -p 127.0.0.1:4318:4318 -p 127.0.0.1:4317:4317 "$image"

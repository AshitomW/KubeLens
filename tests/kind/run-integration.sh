#!/usr/bin/env bash
set -euo pipefail

CLUSTER_NAME="${KIND_CLUSTER_NAME:-kubelens-test}"
NAMESPACE="kubelens-test"
BIN="${KUBELENS_BIN:-./bin/kubelens}"
DIR="$(cd "$(dirname "$0")" && pwd)"

if [[ ! -x "$BIN" ]]; then
  echo "Building kubelens binary..."
  make build
fi

if ! kind get clusters | grep -qx "$CLUSTER_NAME"; then
  echo "Creating Kind cluster $CLUSTER_NAME..."
  kind create cluster --name "$CLUSTER_NAME" --config "$DIR/kind-config.yaml"
fi

CTX="kind-${CLUSTER_NAME}"
kubectl --context "$CTX" create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl --context "$CTX" apply -f -
kubectl --context "$CTX" apply -f "$DIR/scenarios/"

echo "Waiting 45s for failure scenarios to materialize..."
sleep 45

check_rule() {
  local target="$1"
  local expected="$2"
  local out
  out="$($BIN --context "$CTX" -n "$NAMESPACE" investigate "$target" -o json)"
  if ! echo "$out" | grep -q "\"ruleId\": \"$expected\""; then
    echo "FAIL: $target did not report expected ruleId=$expected"
    echo "$out"
    exit 1
  fi
  echo "PASS: $target -> $expected"
}

check_rule "deployment/oom-demo" "workload.oom_killed"
check_rule "deployment/crashloop-demo" "workload.crash_loop"
check_rule "deployment/imagepull-demo" "workload.image_pull_failed"
check_rule "deployment/unschedulable-demo" "workload.scheduling_failed"
check_rule "deployment/readiness-fail-demo" "workload.readiness_probe_failed"

echo "Checking CLI --server parity..."
TMP_DB="$(mktemp -t kubelens-kind.XXXXXX.db)"
"$BIN" serve --context "$CTX" --addr 127.0.0.1:18080 --db "$TMP_DB" >/tmp/kubelens-serve.log 2>&1 &
SERVE_PID=$!
cleanup() {
  kill "$SERVE_PID" >/dev/null 2>&1 || true
  rm -f "$TMP_DB"
  kubectl --context "$CTX" delete namespace "$NAMESPACE" --ignore-not-found=true >/dev/null 2>&1 || true
}
trap cleanup EXIT

for _ in $(seq 1 20); do
  if curl -sf http://127.0.0.1:18080/readyz >/dev/null; then
    break
  fi
  sleep 1
done

API_OUT="$($BIN --server http://127.0.0.1:18080 -n "$NAMESPACE" investigate deployment/imagepull-demo -o json)"
if ! echo "$API_OUT" | grep -q '"ruleId": "workload.image_pull_failed"'; then
  echo "FAIL: CLI --server mode did not match expected ruleId"
  echo "$API_OUT"
  exit 1
fi
echo "PASS: CLI --server parity verified."


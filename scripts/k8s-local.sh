#!/bin/sh
# FlowForge on a local Kubernetes cluster. Free. Needs Docker, kubectl and kind
# (https://kind.sigs.k8s.io).
#
#   scripts/k8s-local.sh up      create the cluster and deploy
#   scripts/k8s-local.sh test    run a workflow, then check the network rules
#   scripts/k8s-local.sh down    delete the cluster
#
# It keeps its own kubeconfig in .kubeconfig-kind, so your other clusters are
# never touched. To use kubectl yourself:
#   export KUBECONFIG="$PWD/.kubeconfig-kind"
set -eu
cd "$(dirname "$0")/.."
export KUBECONFIG="$PWD/.kubeconfig-kind"
CLUSTER=flowforge-learn
KIND=${KIND:-kind}
PORT=${FLOWFORGE_LOCAL_PORT:-8089}
TOKEN=local-dev-token-not-a-secret

case "${1:-}" in
up)
  "$KIND" get clusters | grep -qx "$CLUSTER" || "$KIND" create cluster --name "$CLUSTER" --wait 120s
  docker build -t flowforge:dev .
  # The cluster cannot see your machine's images until they are loaded.
  "$KIND" load docker-image flowforge:dev --name "$CLUSTER"
  kubectl apply -k deploy/k8s/overlays/local
  # The same tag as before looks unchanged to Kubernetes, so restart.
  kubectl -n flowforge rollout restart deployment server worker audit pubsub
  for d in postgres pubsub server worker audit; do
    kubectl -n flowforge rollout status "deployment/$d" --timeout=180s
  done
  echo "Ready. To reach the API:  kubectl -n flowforge port-forward service/api $PORT:8080"
  ;;
test)
  go build -o bin/ ./cmd/flowforge
  kubectl -n flowforge port-forward service/api "$PORT:8080" >/dev/null &
  forward=$!
  trap 'kill $forward 2>/dev/null || true' EXIT
  export FLOWFORGE_API_URL="http://127.0.0.1:$PORT" FLOWFORGE_TOKEN="$TOKEN"
  tries=0
  until bin/flowforge workflow list >/dev/null 2>&1; do
    tries=$((tries + 1))
    [ "$tries" -lt 60 ] || { echo "the API did not answer" >&2; exit 1; }
    sleep 1
  done
  bin/flowforge workflow list | grep -q '^deploy\b' || bin/flowforge workflow create examples/deploy.flow
  bin/flowforge run deploy --wait

  echo "--- network rules"
  # "nc -z" only tries to connect. The programs' image has it.
  can() { kubectl -n flowforge exec "deploy/$1" -c "$1" -- nc -z -w 3 "$2" "$3" >/dev/null 2>&1; }
  failed=0
  expect() { # allowed|blocked from host port
    if can "$2" "$3" "$4"; then got=allowed; else got=blocked; fi
    echo "$2 -> $3:$4  $got"
    [ "$got" = "$1" ] || { echo "  expected $1"; failed=1; }
  }
  expect allowed worker scheduler 8081
  expect blocked worker postgres 5432
  expect blocked worker pubsub 8085
  expect blocked audit scheduler 8081
  expect allowed audit postgres 5432
  exit $failed
  ;;
down)
  "$KIND" delete cluster --name "$CLUSTER"
  rm -f "$KUBECONFIG"
  ;;
*)
  echo "usage: scripts/k8s-local.sh up|test|down" >&2
  exit 2
  ;;
esac

#!/usr/bin/env bash
# Builds and starts the whole system, runs a workflow through it, breaks parts
# of it while another runs, and checks the results.
#
#   scripts/smoke.sh          run and tear down
#   KEEP=1 scripts/smoke.sh   leave it running
set -euo pipefail
cd "$(dirname "$0")/.."
compose() { docker compose -f compose.full.yaml "$@"; }
cli() {
  compose run --rm --no-deps -T -e FLOWFORGE_API_URL=http://gateway:8000 \
    -e FLOWFORGE_TOKEN=local-dev-token-not-a-secret \
    -v "$PWD/examples:/examples:ro" --entrypoint flowforge gateway "$@"
}
fail() { echo "SMOKE FAILED: $*" >&2; compose logs --tail 40 >&2; exit 1; }
cleanup() { [ -n "${KEEP:-}" ] || compose down -v --remove-orphans >/dev/null 2>&1; }
trap cleanup EXIT

compose down -v --remove-orphans >/dev/null 2>&1
compose up -d --build --wait >/dev/null || fail "the system did not start"
echo "ok: system is up"

cli workflow create /examples/video-processing.json
out=$(cli run video-processing --wait) || fail "run: $out"
grep -q ' succeeded$' <<<"$out" || fail "$out"
echo "ok: a workflow ran through the gateway, the queue and the workers"

# Break things during a run: one API server and one worker die.
out=$(cli run video-processing)
id=$(awk '/^execution /{print $2; exit}' <<<"$out")
compose kill server-a >/dev/null
docker kill "$(compose ps -q worker | head -1)" >/dev/null
out=$(cli execution watch "$id") || fail "after the failures: $out"
grep -q "^execution $id succeeded" <<<"$out" || fail "$out"
echo "ok: it finished although a server and a worker were killed"

compose up -d --wait server-a >/dev/null || fail "server-a did not return"

sql() { compose exec -T postgres psql -U flowforge -d flowforge -tAc "$1"; }
for _ in $(seq 1 90); do
  missing=$(sql "select (select count(*) from execution_events) - (select count(*) from audit_log)")
  [ "$missing" = 0 ] && break
  sleep 1
done
[ "$missing" = 0 ] || fail "audit log differs from the event log by $missing"
duplicates=$(sql "select count(*) from (select 1 from audit_log group by execution_id, seq having count(*) > 1) d")
[ "$duplicates" = 0 ] || fail "$duplicates duplicated audit entries"
echo "ok: the audit log matches the event log, with no duplicates"

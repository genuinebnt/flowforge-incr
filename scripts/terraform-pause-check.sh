#!/bin/sh
# Checks, from Terraform's dependency graph, that pausing the learning setup
# (destroying the database and everything that depends on it) removes every
# resource that is billed while idle. See deploy/README.md.
#
# This reads the configuration only. It does not prove what Google bills.
set -eu
cd "$(dirname "$0")/../deploy/terraform"
graph=$(mktemp)
trap 'rm -f "$graph"' EXIT
docker run --rm -v "$PWD:/src:ro" --entrypoint sh hashicorp/terraform:1.16 -c '
  cp -r /src /work && cd /work && rm -rf .terraform backend.tf terraform.tfvars
  terraform init -backend=false -input=false >/dev/null && terraform graph -type=plan' >"$graph" 2>/dev/null ||
  { echo "could not build the graph" >&2; exit 1; }

python3 -I - "$graph" <<'PY'
import re, sys

# Resource types that cost money by the hour. Add to this list with new ones.
BILLED = [
    "google_sql_database_instance", "google_cloud_run_v2_service", "google_cloud_run_v2_worker_pool",
    "google_compute_global_address.lb", "google_compute_global_forwarding_rule",
    "google_compute_security_policy", "google_container_cluster", "google_container_node_pool",
]
START = "google_sql_database_instance.main"

text = open(sys.argv[1]).read()
clean = lambda s: s.replace("[root] ", "").replace(" (expand)", "")
dependents, nodes = {}, set()
for a, b in re.findall(r'"([^"]+)"\s*->\s*"([^"]+)"', text):
    a, b = clean(a), clean(b)
    dependents.setdefault(b, set()).add(a)
    nodes.update([a, b])

removed, todo = {START}, [START]
while todo:
    for n in dependents.get(todo.pop(), ()):
        if n not in removed:
            removed.add(n)
            todo.append(n)

resources = sorted(n for n in nodes if re.fullmatch(r"google_[a-z0-9_]+\.[A-Za-z0-9_]+", n))
billed = [r for r in resources if any(r == b or r.startswith(b + ".") for b in BILLED)]
if START not in billed:
    sys.exit("the graph does not contain the database: the check is broken")
left = [r for r in billed if r not in removed]
print("removed by a pause and billed by the hour:")
for r in billed:
    if r in removed:
        print("  " + r)
if left:
    print("LEFT RUNNING BY A PAUSE:")
    for r in left:
        print("  " + r)
    sys.exit(1)
PY

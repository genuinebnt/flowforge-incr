#!/bin/sh
# Deploys FlowForge to the GKE cluster that Terraform made (step 57).
#
#   scripts/gke-deploy.sh REGION-docker.pkg.dev/PROJECT/flowforge/flowforge@sha256:...
#
# PROJECT and ZONE come from the environment (ZONE defaults to europe-west1-b).
# It keeps its own kubeconfig in .kubeconfig-gke, so other clusters are never
# touched. To use kubectl yourself:  export KUBECONFIG="$PWD/.kubeconfig-gke"
set -eu
cd "$(dirname "$0")/.."
image=${1:?usage: scripts/gke-deploy.sh IMAGE@sha256:DIGEST}
: "${PROJECT:?set PROJECT}"
ZONE=${ZONE:-europe-west1-b}
case "$image" in
  *@sha256:*) ;;
  *) echo "give the image by digest (…@sha256:…), so that it names one build" >&2; exit 2 ;;
esac
export KUBECONFIG="$PWD/.kubeconfig-gke"

gcloud container clusters get-credentials flowforge --zone "$ZONE" --project "$PROJECT"

kubectl apply -f deploy/k8s/base/namespace.yaml

# Secrets go from Secret Manager straight into the cluster through a pipe: not
# onto disk, and not onto a command line, where other processes could see them.
# (Kubernetes Secrets are only encoded, not hidden from anyone who may read
# them. Compare the Secret Manager add-on for GKE.)
read_secret() { gcloud secrets versions access latest --secret "flowforge-$1" --project "$PROJECT"; }
database=$(read_secret database-url)
tokens=$(read_secret api-tokens)
keys=$(read_secret service-key)
# apply_secret NAME: reads KEY=VALUE lines on standard input.
apply_secret() {
  kubectl -n flowforge create secret generic "$1" --from-env-file=/dev/stdin --dry-run=client -o yaml |
    kubectl apply -f -
}
# printf is built into the shell, so the values never appear in a process list.
printf 'FLOWFORGE_DATABASE_URL=%s\nFLOWFORGE_API_TOKENS=%s\nFLOWFORGE_SERVICE_KEYS=%s\n' \
  "$database" "$tokens" "$keys" | apply_secret flowforge-server
printf 'FLOWFORGE_SERVICE_KEYS=%s\n' "$keys" | apply_secret flowforge-worker
printf 'FLOWFORGE_DATABASE_URL=%s\n' "$database" | apply_secret flowforge-audit

# Fill in a copy of the manifests; the files in the repository stay as they are.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R deploy/k8s/. "$work/"
for file in "$work"/overlays/gke/*.yaml; do
  sed -e "s|PROJECT_ID|$PROJECT|g" -e "s|IMAGE_NAME|${image%@*}|g" -e "s|IMAGE_DIGEST|${image#*@}|g" \
    "$file" >"$file.new"
  mv "$file.new" "$file"
done
kubectl apply -k "$work/overlays/gke"
# Secrets are read only when a pod starts.
kubectl -n flowforge rollout restart deployment server worker audit
for d in server worker audit; do
  kubectl -n flowforge rollout status "deployment/$d" --timeout=600s
done
echo "Reach the API with:  kubectl -n flowforge port-forward service/api 8089:8080"

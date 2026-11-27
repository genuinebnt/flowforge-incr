# 57: Kubernetes, locally and on GKE

**Goal:** run the same system on Kubernetes, and see what Cloud Run was doing
for you. **Learn it on your machine first, for free.** Use GKE for what only
Google provides.

## What is here

```text
deploy/k8s/base/            the same everywhere
deploy/k8s/overlays/local/  + PostgreSQL and a Pub/Sub stand-in, public secrets
deploy/k8s/overlays/gke/    + Cloud SQL, Pub/Sub, identities, autoscaling, metrics
deploy/terraform/gke.tf     cluster, Spot node pool, Workload Identity
scripts/k8s-local.sh        up, test, down on a local cluster (kind)
scripts/gke-deploy.sh       secrets from Secret Manager, then apply
```

## Part one: local, free

Install [kind](https://kind.sigs.k8s.io/docs/user/quick-start/) and `kubectl`.

```sh
scripts/k8s-local.sh up
scripts/k8s-local.sh test
export KUBECONFIG="$PWD/.kubeconfig-kind"
kubectl -n flowforge get pods
scripts/k8s-local.sh down
```

Read each file in `base/` before you apply it. Then:

1. **Self-healing.** Delete a server pod. Watch what replaces it.
2. **A restart you will see.** On a first start a server may exit once because
   PostgreSQL is not ready, and Kubernetes restarts it. Find the log with
   `kubectl logs --previous`.
3. **Rolling update.** Run `kubectl -n flowforge rollout restart deployment/server`
   while a workflow runs. Which settings keep the API up?
4. **Probes.** Point the readiness probe at a wrong path. What happens to the
   rollout, and to the old pods?
5. **Network rules.** Delete `worker-outgoing`, then test the connection from a
   worker to `postgres:5432`. It is still blocked. Why? Which second rule must
   go before it opens?
6. **Limits.** Set the server's memory limit very low. Find the reason the pod
   was killed.
7. **Disruption.** Drain the node with `kubectl drain`. What does the
   `PodDisruptionBudget` change? Try it on a cluster with more than one node.

## Part two: GKE

In `terraform.tfvars`:

```hcl
enable_cloud_run     = false
enable_gke           = true
enable_cloud_tasks   = false
enable_load_balancer = false
```

Then, after the image is pushed (`deploy/README.md`):

```sh
terraform -chdir=deploy/terraform apply
PROJECT="$PROJECT" scripts/gke-deploy.sh "$IMAGE@sha256:…"
export KUBECONFIG="$PWD/.kubeconfig-gke"
kubectl -n flowforge port-forward service/api 8089:8080
```

The API has **no public address**, on purpose. A Service of type
`LoadBalancer`, or a Gateway, makes Google create a load balancer that
**Terraform does not know about**. The pause command would not remove it, and
it would keep costing money. If you try one, delete it with `kubectl` and check
the console **before** you pause.

| Learn | Try |
|---|---|
| Workload Identity | remove the annotation on `server`, restart, and read the publish error |
| Spot nodes | find a preemption in the logs, or delete a node and watch the runs |
| Cluster autoscaler | scale workers until pods are `Pending`, and watch a node arrive |
| Managed Prometheus | with `enable_observability`, open the step 53 dashboard |
| HPA | watch it **not** scale on a growing queue; read `autoscaling.yaml` |

### Exercise: scale on the queue

Make the autoscaler use `flowforge_backlog_oldest_seconds{queue="jobs"}`. Look
at Google's guide to autoscaling on external metrics, and at KEDA. Which is the
better signal: the number of waiting jobs, or the age of the oldest?

## Not covered

Traces are not collected on GKE: add the collector as a second container or a
Deployment. Also left for you: Autopilot, regional clusters, the Gateway API,
Config Connector, Binary Authorization and the Secret Manager add-on.

## Porting notes

The manifests need what the Terraform needs (see `deploy/README.md`), plus:
the programs must run as user 10001 with a **read-only file system**, and the
image needs `nc` for the network test.

## Checked and not checked

- **Run on a real local cluster:** every pod became ready, a workflow succeeded,
  and the network rules allowed and blocked what they should. Removing both
  layers of rules opened the blocked path, so the test can tell the difference.
  A workflow also succeeded while a server and a worker were force-deleted,
  though it was too short to show another process taking over their work.
- **GKE overlay:** passes a schema check. The deploy script ran against a local
  cluster with a stand-in for `gcloud`; secrets and settings arrived intact.
- **Not checked:** no GKE cluster has been created. Workload Identity, private
  nodes, the managed Prometheus scrape and Spot behaviour are untested.

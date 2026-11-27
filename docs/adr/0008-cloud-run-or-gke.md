# 0008. Cloud Run, not GKE

Status: accepted. Written after the fact, from the code in this repository.

## Context

The services are stateless containers, and there is one image.

## Decision

Cloud Run services for the API and scheduler, worker pools for workers and the audit consumer. No Kubernetes.

## Consequences

Less to operate. The scheduler needs an always-on instance with CPU. GKE would be worth revisiting for task types needing special hardware, strong isolation or fine placement. This design has not been run on Google Cloud.

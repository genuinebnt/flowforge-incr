# 54: Cloud Tasks in the cloud

**Goal:** run the code from step 42 against the real service.

## What is here

`deploy/terraform/tasks.tf`: a queue with rate and retry limits, an identity for
the calls, three narrow permissions, a shared token in Secret Manager and the
server's settings. Turn it on with `enable_cloud_tasks = true`.

## Two checks on one request

| Check | Made by | Proves |
|---|---|---|
| Identity token (OIDC) | Cloud Run, if the service is private | the caller is the wake service account |
| `X-Wake-Token` header | FlowForge | the caller knows the shared secret |

The API service is public here, so Cloud Run does not enforce the first. The
application's check is what protects the endpoint.

## Be clear about what it does

The servers never scale to zero in this setup, so polling would find the work
without any wake-up. **Cloud Tasks adds no benefit here except learning it.**

Scaling to zero would need more than this. The workers keep asking the scheduler
for jobs, so it is never idle, and the dispatcher needs CPU between requests.
Pausing with Terraform (`deploy/README.md`) is what saves money.

## Try it

```sh
bin/flowforge workflow create examples/flaky.json
bin/flowforge run flaky --wait
```

`unreliable` fails twice, so the run waits twice.

1. Open the `flowforge-wake` queue in the console while it waits.
2. Find `POST /hooks/wake` in the API service's logs.
3. Pause the queue in the console and run again. The run still finishes. Why?
4. Remove the `serviceAccountUser` grant and apply. What fails, and does the run
   still finish? Put it back.

## Porting notes

Port step 42 first. You need one method, `tasks.create`, so calling the Cloud
Tasks REST API directly is enough if you prefer not to add a client library. Treat "already exists" as success.

## Checked and not checked

Terraform plans correctly with a fake provider. Step 42 tests the request against
a hand-written fake. **Nothing has called real Cloud Tasks.**

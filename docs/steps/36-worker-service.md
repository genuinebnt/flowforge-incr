# 36: Workers as their own service

**Goal:** run tasks on as many machines as the work needs.

## Contract

- The scheduler serves `FLOWFORGE_INTERNAL_LISTEN` for workers.
- `flowforge-worker` needs only `FLOWFORGE_SCHEDULER_URL`.
- Killing a worker loses nothing: its jobs go to another after the lease expires.

## Why this service, and why now

Task execution is the part that needs to scale alone, can crash for its own
reasons and should not hold database credentials. Those are reasons to extract a
service. "It could be a microservice" is not one.

## Design

- Workers **pull**. No registry, no discovery, and backpressure comes free.
- `workerapi.Client` implements `jobs.Source`, so the worker loop from step 35
  did not change at all.
- The internal API has its own port.

**It has no authentication yet.** Bind it to loopback or a private network until
step 37.

## Think about

Pulling means polling. How would long polling change the protocol? What would
pushing jobs require that pulling does not?

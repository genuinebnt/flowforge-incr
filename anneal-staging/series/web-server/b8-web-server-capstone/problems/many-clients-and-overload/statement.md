**Capstone, step 6 of 10.** `Config` gains `workers` (default 4) and `queue_cap` (default 16, at least 1).

- Up to `workers` connections are served at the same time. The number of threads must not grow with the number of clients.
- Up to `queue_cap` further connections wait. When all workers are busy and `queue_cap` connections are waiting, a new connection is answered `503 Service Unavailable` with `Retry-After: 1` and closed. Accepted connections are all served.
- As in step 5, the 503 must reach the client followed by a normal end of stream, whether its request was already on the way, is sent as the refusal arrives, or never comes. (A server cannot wait for ever for bytes sent much later.)
- A refused client must not keep the server from accepting and refusing others.
- A panic while serving a connection costs no worker.

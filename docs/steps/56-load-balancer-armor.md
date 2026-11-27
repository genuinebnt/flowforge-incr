# 56: Load balancer and Cloud Armor

**Goal:** a public front door you control, with protection before the servers.
It is the managed version of the gateway you built in steps 38 and 39.

> **Billed by the hour, used or not.** Turn it on to study it, then off.

## Compare with your own gateway

| Your gateway (38, 39) | Google's load balancer |
|---|---|
| list of backends | backend service and network endpoint group |
| health checks | built in; for serverless backends the platform handles health |
| routing in code | URL map |
| load shedding | Cloud Armor rate rules, at the edge |
| you run it | Google runs it |

## What is here

- `deploy/terraform/loadbalancer.tf`: address, certificate, network endpoint
  group, security policy, backend service, URL map, HTTPS proxy and one
  forwarding rule.
- With it on, the API accepts traffic only through it.
- `scripts/terraform-pause-check.sh`: checks that a pause removes everything
  billed by the hour.

## A code fix this step needed

Google's load balancer appends **two** entries to `X-Forwarded-For`: the caller,
then its own address. The server read only the last one, so behind the balancer
every caller would have looked the same, and ten failed sign-ins by anyone would
have throttled everyone. It now reads from the right and steps over trusted
proxies. A test reproduces the old failure.

This is the one change to the programs in the Google Cloud steps, so **port it**:
see `internal/api/ratelimit.go` and `clientaddress_test.go`.

## You need a domain

Set `domain`, then create an A record pointing at the `load_balancer_ip` output.
The certificate can take a long time to become active. A pause removes the
address, so next session the record needs the new one. Plan a longer session.

If you have no domain, skip this step's deployment and read the Terraform.

## Try it

1. Call the `run.app` address of the API. It should be refused.
2. Send more than `armor_requests_per_minute` requests. Find the denials in the
   load balancer's logs.
3. Send a query that looks like SQL injection. Because the rule is in preview,
   it passes. Find what the log says it would have done. Then decide whether you
   would enforce it, given that workflow files are free text.
4. Check what address the server logs for you, with and without
   `trusted_proxies`.

## Checked and not checked

The plan tests pass with a fake provider, and the dependency graph shows a pause
removing the billed parts. The new address logic has tests. **No load balancer
has been created**, so the certificate, Cloud Armor's rules and the real header
on Cloud Run are all untested.

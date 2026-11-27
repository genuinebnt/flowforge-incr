# Learning Google Cloud with FlowForge

This setup is for learning. Start it when you are developing, and pause it when
you stop. It is not meant for production.

**Nobody has run it on Google Cloud yet.** Terraform accepts the files, and the
image builds for Cloud Run's processor. Expect to debug the first deployment.

## What you will learn

Take them in this order. Each has a step page in `docs/steps/` with exercises.

| # | Services | What they do here | Switch (in `terraform.tfvars`) | Step |
|---|---|---|---|---|
| 1 | Cloud Run services and worker pools, Cloud SQL | the programs and the database | on by default | 47 |
| 2 | VPC, private services access, Private Google Access | private paths | on by default | 47 |
| 3 | IAM, service accounts, Secret Manager | one identity per program | on by default | 47 |
| 4 | Pub/Sub | events, ordering, dead letters | on by default | 32–34 |
| 5 | Artifact Registry, Cloud Storage | images and Terraform state | on by default | 47 |
| 6 | Cloud Monitoring, Cloud Trace, Cloud Logging | metrics, traces, logs, alerts | `enable_observability` | [53](../docs/steps/53-cloud-observability.md) |
| 7 | Cloud Tasks | wake-ups at a chosen time | `enable_cloud_tasks` | [54](../docs/steps/54-cloud-tasks.md) |
| 8 | Cloud Build, Workload Identity Federation | builds, sign-in without keys | `enable_cloud_build`, `github_repository` | [55](../docs/steps/55-cloud-build.md) |
| 9 | Cloud Load Balancing, Cloud Armor | public front door and protection | `enable_load_balancer` (needs a domain) | [56](../docs/steps/56-load-balancer-armor.md) |
| 10 | GKE, Workload Identity, managed Prometheus | the same system on Kubernetes | `enable_gke` | [57](../docs/steps/57-gke.md) |

**Start GKE on your own machine** (step 57, part one). It is free.

Not covered: Cloud Scheduler, Cloud Deploy, Eventarc, Workflows, Memorystore,
BigQuery, Cloud DNS, Cloud NAT, Cloud CDN.

## Cost, with a $30 limit

- **Use a separate project.** You can see its costs alone, and delete everything
  by deleting the project.
- **Set a budget alert** (below). An alert only tells you. **It does not stop
  spending.** Nothing in this setup caps your bill.
- **Pause after every session.** This matters more than every other choice.

### Rough hourly cost while running

| Setup | About per hour | Hours for $30 | Left on for a day |
|---|---|---|---|
| Cloud Run, example settings, observability off | $0.29 | 100 | $7 |
| The same with observability on | $0.38 | 79 | $9 |
| Adding the load balancer and Cloud Armor | + $0.04 | | + $1 |
| GKE instead of Cloud Run, 1–2 Spot nodes | $0.11–0.15 | 200–270 | $3–4 |

**These are estimates, not a quote.** They use the first rates shown on Google's
pricing pages in November 2026 for [Cloud SQL](https://cloud.google.com/sql/pricing),
[Cloud Run](https://cloud.google.com/run/pricing),
[Spot machines](https://cloud.google.com/spot-vms/pricing),
[load balancing](https://cloud.google.com/load-balancing/pricing) and
[Cloud Armor](https://cloud.google.com/armor/pricing). Your region may differ.
Spot prices change. Free allowances are ignored. **Left out:** disks, stored
images, network traffic, logs, metrics, traces, alerts, builds, Pub/Sub, Cloud
Tasks and tax.

The GKE rows assume the [free tier credit](https://cloud.google.com/kubernetes-engine/pricing)
covers the management fee of one zonal cluster. It is $0.10 an hour, shared by
your whole billing account. If you do not get the credit, add it.

How the first row adds up: database (1 vCPU, 3.75 GB) $0.07, two server
services (1 vCPU each) $0.14, two worker pool instances $0.08.

### Why not scale to zero?

Cloud Run can scale services to zero, but it would save little here. Workers
keep asking the scheduler for jobs, so it is never idle. The dispatcher works
between requests. The database does not scale to zero. **Pausing with Terraform
removes the costly parts.**

### Free trial

Google offers [trial credit](https://cloud.google.com/signup-faqs) to people
who have never been paying customers of Google Cloud, Maps Platform or Firebase
and have not had the trial before. A new Google account does not make you
eligible again. The trial lasts about 90 days whether you use it or not, so
**start it when you are ready to deploy**. The FAQ says that if you do not
upgrade to a paid account, your resources stop when the trial ends. Trial
accounts have some limits; whether any affect this setup was not checked.

## Once per project

You need [gcloud](https://cloud.google.com/sdk/docs/install),
[Terraform](https://developer.hashicorp.com/terraform/install) 1.9 or later,
Docker, and a project with billing enabled. Run these from the repository root.

```sh
export PROJECT=your-project-id REGION=europe-west1

gcloud auth login
gcloud auth application-default login      # Terraform uses this login
gcloud config set project "$PROJECT"
gcloud services enable serviceusage.googleapis.com \
  cloudresourcemanager.googleapis.com storage.googleapis.com \
  billingbudgets.googleapis.com
```

Set the budget alert now. Find the account id with
`gcloud billing accounts list`. The currency must be your billing account's.

```sh
gcloud billing budgets create --billing-account=YOUR-ACCOUNT-ID \
  --display-name=flowforge --budget-amount=30USD \
  --filter-projects="projects/$PROJECT" \
  --threshold-rule=percent=0.25 --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 --threshold-rule=percent=1.0
```

Create a private bucket for Terraform's state. The state contains passwords.

```sh
gcloud storage buckets create "gs://$PROJECT-tfstate" --location="$REGION" \
  --uniform-bucket-level-access --public-access-prevention
gcloud storage buckets update "gs://$PROJECT-tfstate" --versioning
```

Prepare your settings:

```sh
cd deploy/terraform
cp backend.tf.example backend.tf                  # set the bucket name
cp terraform.tfvars.example terraform.tfvars      # set project, region, token
openssl rand -hex 24                              # a value for your token
terraform init
```

The example settings choose a database without a standby, one worker, at most
one instance of each server service, and no deletion protection. They also turn
on observability, Cloud Tasks and Cloud Build. The load balancer and GKE are
off. For your first deployment, consider turning all the optional parts off and
adding them one at a time.

## Build and push the image

Cloud Run needs the image repository to exist first, so create only that:

```sh
terraform apply -target=google_artifact_registry_repository.images
cd ../..

export IMAGE="$REGION-docker.pkg.dev/$PROJECT/flowforge/flowforge"
gcloud auth configure-docker "$REGION-docker.pkg.dev"
docker build --platform linux/amd64 -t "$IMAGE:dev" .
docker push "$IMAGE:dev"
gcloud artifacts docker images describe "$IMAGE:dev" \
  --format='value(image_summary.fully_qualified_digest)'
```

`--platform` matters on an ARM Mac: Cloud Run runs `linux/amd64`.

Put the printed value in `image` in `terraform.tfvars`. It ends in `@sha256:…`,
so it names exactly one build. Repeat this section after changing code.

You can also build with Cloud Build (step 55), which needs no `--platform`.
Create what it needs first:

```sh
terraform apply -target=google_artifact_registry_repository.images \
  -target=google_artifact_registry_repository_iam_member.build_pushes \
  -target=google_storage_bucket_iam_member.build_reads_source \
  -target=google_project_iam_member.build_logs
```

## Start a session

This is for Cloud Run. For GKE, follow [step 57](../docs/steps/57-gke.md).

```sh
cd deploy/terraform
terraform plan      # read it: this is where you learn what Terraform will do
terraform apply
cd ../..

make build
export FLOWFORGE_API_URL="$(terraform -chdir=deploy/terraform output -raw api_url)"
export FLOWFORGE_TOKEN=the-token-from-your-tfvars
bin/flowforge workflow create examples/deploy.flow
bin/flowforge run deploy --wait
```

Check each path:

1. **The run finishes.** The API reached the database, and a worker reached the
   scheduler. Servers here run no tasks themselves.
2. **Events arrive.** In Pub/Sub, the `flowforge-audit` subscription's
   unacknowledged message count returns to zero.
3. **Nothing was set aside.** The `flowforge-events-dead` subscription has no
   messages.
4. **The logs are clean.** Read them for all four Cloud Run resources.

The database starts empty after every pause, so create your workflows again.

## Pause when you stop

```sh
cd deploy/terraform
terraform destroy -target=google_sql_database_instance.main
```

**Read the list before typing `yes`.** Terraform also destroys what depends on
the database: the database and its user, the secret versions, the Cloud Run
services and worker pools, the GKE cluster and its nodes, and the load balancer
with its address and security policy. `scripts/terraform-pause-check.sh` checks
this from the configuration. It has not been seen against real resources.

**Anything you created outside Terraform stays**, and may keep costing money.
In particular, a Kubernetes Service of type `LoadBalancer`, a Gateway or a
volume makes Google create resources of its own. Delete them first.

**This deletes your data.** It keeps the network, topics, subscriptions, empty
secrets, service accounts, image repository, buckets, the Cloud Tasks queue,
the GitHub sign-in setup, the dashboard and the alerts. Some may still cost a
little, such as stored images or alert policies. `terraform apply` brings the
rest back.
Terraform warns that `-target` is for exceptional use. Here it is deliberate.

Then check that nothing was left running:

```sh
gcloud sql instances list
gcloud run services list
gcloud run worker-pools list
gcloud container clusters list
gcloud compute forwarding-rules list
gcloud compute addresses list      # the database's reserved range is expected
gcloud compute disks list
```

Also look for database backups in the console, and check your billing report.

## Remove everything

The simplest way is to delete the learning project:

```sh
gcloud projects delete "$PROJECT"
```

This removes **everything in the project**, so first make sure it holds nothing
else.

`terraform destroy` is useful practice, but may not finish in one go. Google
says to [wait 1–2 hours](https://docs.cloud.google.com/run/docs/configuring/vpc-direct-vpc)
after removing Cloud Run services before deleting their subnet. The private
connection to the database can also delay deleting the network.

## If something fails

These are places to look. None has been seen in a real deployment.

| You see | Check |
|---|---|
| A Google 404 page for `/healthz` or `/readyz` | Cloud Run [reserves some paths ending in `z`](https://docs.cloud.google.com/run/docs/known-issues). Test with the commands above instead. |
| The `allUsers` binding is refused | an organization policy that restricts who may be granted access |
| Runs stay unfinished | worker logs, then the [private networking](https://docs.cloud.google.com/run/docs/securing/private-networking) path to the scheduler |
| A server does not start | its logs: usually a setting or the database connection |
| Dead-letter access fails on the first apply | whether Pub/Sub's own service account exists yet; apply again |
| Failed sign-ins throttle other people | `trusted_proxies` in `terraform/variables.tf` |

## Deploying your Rust version

The same Terraform can run your port if the image keeps these:

- programs named `flowforge-server`, `flowforge-worker` and `flowforge-audit` on
  the `PATH`, built for `linux/amd64`;
- the settings in `terraform/run.tf`, under the same names;
- the public API on port 8080 and the workers' API on port 8081;
- database migrations at startup, safe when several programs start together;
- a clean stop within 10 seconds of `SIGTERM`.

The full setup expects what the Go version has by step 40, plus the container
from step 41. The load balancer also needs the address fix from step 56. Before your port gets there, deploy the **Go** image to learn the
services. Later, swap in yours and compare.

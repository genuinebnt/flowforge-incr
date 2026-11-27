# Learning Google Cloud with FlowForge

This setup is for learning. Start it when you are developing, and pause it when
you stop. It is not meant for production.

**Nobody has run it on Google Cloud yet.** Terraform accepts the files, and the
image builds for Cloud Run's processor. Expect to debug the first deployment.

## What you will learn

| Service | What it does here | Where to look | Steps |
|---|---|---|---|
| Artifact Registry | holds the container image | `terraform/main.tf` | 41, 47 |
| VPC, private services access, Private Google Access | private paths to the database and scheduler | `terraform/main.tf`, `run.tf` | 47 |
| Cloud SQL | PostgreSQL | `terraform/data.tf` | 8, 9 |
| Pub/Sub | events, ordering, dead letters | `terraform/data.tf` | 32–34 |
| Secret Manager | database address, tokens, signing key | `terraform/data.tf` | 16, 37 |
| IAM and service accounts | one identity per service | `terraform/iam.tf` | 37, 47 |
| Cloud Run services | API and scheduler | `terraform/run.tf` | 10, 47 |
| Cloud Run worker pools | workers and audit consumer | `terraform/run.tf` | 34, 36 |
| Cloud Storage | Terraform state | `terraform/backend.tf.example` | 47 |
| Cloud Logging | the programs' logs | Google Cloud console | 17 |

Not set up here: Cloud Tasks (the code supports it, step 42), Cloud Monitoring,
Cloud Trace, Cloud Build, a load balancer with Cloud Armor, and GKE.

## Cost

Three things matter.

- **Use a separate project.** You can see its costs alone, and delete everything
  by deleting the project.
- **Set a budget alert** under Billing → Budgets & alerts. An alert only tells
  you. **It does not stop spending.**
- **Pause after every session.** While running, the database, two server
  services and the worker pools are on all the time, used or not.

This guide gives no prices. Check the
[pricing calculator](https://cloud.google.com/products/calculator), then your
billing report a day after your first session.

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
  cloudresourcemanager.googleapis.com storage.googleapis.com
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
one instance of each server service, and no deletion protection.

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

## Start a session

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
the database: the database and its user, the secret versions, both server
services with their access rules, and both worker pools.

**This deletes your data.** It keeps the network, topics, subscriptions, empty
secrets, service accounts, image repository and state bucket. Some may still
cost a little, such as stored images. `terraform apply` brings the rest back.
Terraform warns that `-target` is for exceptional use. Here it is deliberate.

Then check that nothing was left running:

```sh
gcloud sql instances list
gcloud run services list
gcloud run worker-pools list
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
from step 41. Before your port gets there, deploy the **Go** image to learn the
services. Later, swap in yours and compare.

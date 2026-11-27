# 55: Cloud Build and keyless sign-in

**Goal:** build the image away from your laptop, without storing a key anywhere.

## What is here

- `cloudbuild.yaml`: build and push in Google Cloud.
- `.gcloudignore`: what may be uploaded. Everything else stays on your machine.
- `deploy/terraform/build.tf`: a build account with three permissions, a source
  bucket that empties itself, and Workload Identity Federation for GitHub.
- `.github/workflows/image.yml`: a manual workflow that pushes an image.

## Why no keys

| | Service account key | Federation |
|---|---|---|
| Lives | in a file or a CI secret | nowhere |
| Expires | never, unless rotated | in about an hour or less |
| If leaked | works from anywhere | already limited to one repository and branch |

## The line that matters

`attribute_condition` in `build.tf`. GitHub issues tokens to every repository
from one address. The condition is what makes yours special. Read it, then
explain what would happen without it.

## Use Cloud Build

```sh
# from the repository root, after "terraform apply" with enable_cloud_build
gcloud meta list-files-for-upload          # check what would be sent
gcloud builds submit . --config=cloudbuild.yaml \
  --substitutions=_REGION="$REGION" \
  --service-account="$(terraform -chdir=deploy/terraform output -raw build_service_account)" \
  --gcs-source-staging-dir="gs://$(terraform -chdir=deploy/terraform output -raw build_source_bucket)/source"
```

## Try it

1. Build once on your laptop and once in Cloud Build. Compare times and logs.
2. Remove `logging.logWriter` from the build account and build. Read the error.
3. With GitHub: run the `image` workflow from another branch. It must be refused.

## Porting notes

Only the `Dockerfile` changes for Rust. A release build takes far longer than a
Go build: raise `timeout` in `cloudbuild.yaml`, and look at how to cache
compiled dependencies between builds, because Cloud Build starts empty each time.

## Checked and not checked

Terraform plans with a fake provider, and refuses a repository without its id.
**No build has run in Google Cloud and the workflow has never run.**

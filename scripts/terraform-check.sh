#!/bin/sh
# Checks the Terraform without a Google account: format, validity and the
# tests in deploy/terraform/tests. Uses Terraform in a container.
set -eu
cd "$(dirname "$0")/../deploy/terraform"
docker run --rm -v "$PWD:/src:ro" --entrypoint sh hashicorp/terraform:1.16 -c '
  cp -r /src /work && cd /work && rm -rf .terraform backend.tf terraform.tfvars
  terraform fmt -check -recursive -diff &&
  terraform init -backend=false -input=false -no-color >/dev/null &&
  terraform validate -no-color &&
  terraform test -no-color'

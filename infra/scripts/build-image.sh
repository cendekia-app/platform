#!/usr/bin/env bash
# Build one commit's backend image for staging with Cloud Build, and print it by digest on stdout. An image that the
# repository already holds for the commit is reused, never rebuilt, so the migrate job and the api run the same bytes.
#
#   infra/scripts/build-image.sh [commit]
#
# Needs: gcloud signed in on cendekia-dev with rights to submit builds and to act as cendekia-staging-build, and
# OpenTofu applied for staging (infra/build.tf). It does not need Docker.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
commit="$(git rev-parse --verify "${1:-HEAD}^{commit}")"
project="cendekia-dev"
repository="asia-southeast1-docker.pkg.dev/${project}/cendekia-staging"
image="${repository}/backend:${commit}"

# Listing fails loudly on a permission or network error, so an error is never read as "not built yet".
existing="$(gcloud artifacts docker images list "$repository" --project "$project" --include-tags \
  --filter="tags:${commit}" --format='value(version)')"
if [[ -z "$existing" ]]; then
  echo "==> Build ${image} with Cloud Build" >&2
  work="$(mktemp -d)"
  trap 'rm -rf "$work"' EXIT
  git archive --format=tar.gz -o "${work}/source.tar.gz" "$commit" go.mod go.sum apps/backend
  gcloud builds submit "${work}/source.tar.gz" --project "$project" \
    --config infra/cloudbuild.yaml --substitutions "_COMMIT=${commit},_IMAGE=${image}" \
    --gcs-source-staging-dir "gs://cendekia-staging-build/source" >&2
else
  echo "==> ${image} exists; not rebuilding" >&2
fi

digest="$(gcloud artifacts docker images describe "$image" --project "$project" --format 'value(image_summary.digest)')"
echo "${repository}/backend@${digest}"

#!/usr/bin/env bash
# Deploy one commit's backend to a Cloud Run environment by hand, until the deploy workflow in spec 0002 exists.
# It follows that spec's order: build one image, run /job migrate, start a revision with no traffic, smoke test it,
# then move traffic. A failed step leaves the previous revision serving. Staging builds with Cloud Build and reuses the
# commit's image if it exists (build-image.sh).
#
#   infra/scripts/deploy.sh <development|staging|production> <version>
#   infra/scripts/deploy.sh production v0.1.0
#
# Needs: gcloud signed in with deploy rights on the environment's project, curl, and OpenTofu applied for that
# environment (docs/runbooks/first-staging-deploy.md, first-production-deploy.md). Development and production also
# need docker with buildx. Run it from a clean checkout of the commit.
set -euo pipefail

env_name="${1:?usage: deploy.sh <development|staging|production> <version>}"
version="${2:?usage: deploy.sh <development|staging|production> <version>}"
region="asia-southeast1"

case "$env_name" in
  development | staging) project="cendekia-dev" ;;
  production) project="cendekia-prod" ;;
  *) echo "unknown environment: $env_name" >&2; exit 1 ;;
esac
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "version must look like v0.1.0 or v0.1.0-rc.1, got $version" >&2
  exit 1
fi

cd "$(git rev-parse --show-toplevel)"
if [[ -n "$(git status --porcelain)" ]]; then
  echo "the working tree has changes; deploy only a committed, pushed commit" >&2
  exit 1
fi
commit="$(git rev-parse HEAD)"
if ! git branch -r --contains "$commit" | grep -q .; then
  echo "commit $commit is not on any remote branch; push it first" >&2
  exit 1
fi

name="cendekia-${env_name}"
service="${name}-api"
job="${name}-migrate"
image="${region}-docker.pkg.dev/${project}/${name}/backend:${commit}"
tag="c${commit:0:7}"

echo "==> ${env_name} (${project}): ${version} at ${commit}"
read -r -p "Type the environment name to continue: " answer
[[ "$answer" == "$env_name" ]] || { echo "stopped"; exit 1; }

if [[ "$env_name" == "staging" ]]; then
  image_at_digest="$(infra/scripts/build-image.sh "$commit")"
  digest="${image_at_digest##*@}"
else
  echo "==> Build and push ${image}"
  gcloud auth configure-docker "${region}-docker.pkg.dev" --quiet
  docker buildx build --platform linux/amd64 -f apps/backend/Dockerfile \
    --build-arg COMMIT="$commit" -t "$image" --push .
  digest="$(gcloud artifacts docker images describe "$image" --project "$project" --format 'value(image_summary.digest)')"
  image_at_digest="${image%:*}@${digest}"
fi
echo "    digest ${digest}"

echo "==> Record what serves now (rollback target)"
gcloud run services describe "$service" --project "$project" --region "$region" \
  --format 'value(status.traffic)' || true

echo "==> Migrate"
gcloud run jobs update "$job" --project "$project" --region "$region" --image "$image_at_digest" --quiet
gcloud run jobs execute "$job" --project "$project" --region "$region" --wait

echo "==> New revision with no traffic, tag ${tag}"
gcloud run deploy "$service" --project "$project" --region "$region" --image "$image_at_digest" \
  --no-traffic --tag "$tag" --update-env-vars "APP_VERSION=${version}" --quiet
tag_url="$(gcloud run services describe "$service" --project "$project" --region "$region" \
  --format json | python3 -c "import json,sys; t=[x for x in json.load(sys.stdin)['status']['traffic'] if x.get('tag')=='$tag']; print(t[0]['url'])")"

echo "==> Smoke test ${tag_url}"
smoke() {
  local base="$1"
  curl -fsS --max-time 30 "${base}/health" | grep -q '"status":"ok"'
  curl -fsS --max-time 30 "${base}/version" | grep -q "\"commit\":\"${commit}\""
  curl -fsS --max-time 30 "${base}/version" | grep -q "\"version\":\"${version}\""
  # Signed out, a protected endpoint must refuse with 401: proves routing and the auth middleware.
  test "$(curl -s -o /dev/null -w '%{http_code}' --max-time 30 "${base}/api/v1/finance/collection-refunds")" = 401
}
if ! smoke "$tag_url"; then
  echo "smoke test failed on ${tag_url}; traffic stays on the previous revision" >&2
  exit 1
fi

echo "==> Move all traffic to ${tag}"
gcloud run services update-traffic "$service" --project "$project" --region "$region" --to-tags "${tag}=100" --quiet
service_url="$(gcloud run services describe "$service" --project "$project" --region "$region" --format 'value(status.url)')"
if ! smoke "$service_url"; then
  echo "smoke test failed after the switch; roll back with docs/runbooks/roll-back-a-release.md" >&2
  exit 1
fi
echo "==> Done: ${service_url} serves ${version} (${digest})"

#!/usr/bin/env bash
# The deployments build beside the tests of the same CI run. This holds everything that changes the
# live versions until the run's `CI result` job has passed, and fails when it did not.
set -euo pipefail

for _ in $(seq 1 360); do
  state="$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/jobs?per_page=100" \
    --jq '.jobs[] | select(.name == "CI result") | .conclusion // .status' || true)"
  case "$state" in
    success)
      echo "The checks passed."
      exit 0
      ;;
    failure | cancelled | skipped | timed_out | action_required | neutral | stale)
      echo "::error::The checks ended with: $state. Nothing is deployed."
      exit 1
      ;;
  esac
  sleep "${CI_RESULT_POLL_SECONDS:-5}"
done
echo "::error::The checks did not finish in time. Nothing is deployed."
exit 1

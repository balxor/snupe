# CI and SCM Integration

## Integration methods

| Method | Trigger | Code access | Use when |
|--------|---------|-------------|----------|
| SCM App/Webhook | SCM event | Platform clones with app token | Default |
| CI CLI | CI job runs `sast-cli scan` | CI runner workspace | Customer wants scans inside CI |
| Pull agent | Agent polls job queue | Customer network | Code may not leave customer network |

## GitHub

- GitHub App with permissions: `contents: read`, `pull_requests: write`, `checks: write`, `metadata: read`.
- Events: `pull_request` (opened, synchronize, reopened), `push` to default branch, `installation`.
- Results posted through the Checks API (check run with annotations, max 50 per request, batched).

## GitLab

- Group or project access token with scopes `read_repository`, `api`.
- Events: Merge request hook, Push hook.
- Results posted as MR discussion threads on diff lines (Discussions API) and a commit status via the Commit Status API.
- Optional: SARIF converted to GitLab SAST report format (`gl-sast-report.json`) for customers who use the GitLab Security dashboard.

## Bitbucket (Data Center and Cloud)

- Code Insights API for reports and annotations.
- Webhook events: `pr:opened`, `pr:from_ref_updated`.

## CI CLI

```yaml
# .gitlab-ci.yml
sast:
  stage: test
  image: registry.internal/sast/cli:1
  script:
    - sast-cli scan --project "$CI_PROJECT_PATH" --base "$CI_MERGE_REQUEST_DIFF_BASE_SHA" --wait --fail-on-gate
  variables:
    SAST_TOKEN: $SAST_PROJECT_TOKEN
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
```

```yaml
# GitHub Actions
- uses: internal/sast-action@v1
  with:
    token: ${{ secrets.SAST_TOKEN }}
    fail-on-gate: true
```

The CLI runs analyzers locally from the same runner images, uploads SARIF only, and waits for the gate decision.

## MR comment format

One summary comment per MR, updated in place:

```
SAST scan: FAIL (rule pack 2.4.1)
New findings: 2 high, 1 medium. Fixed: 1.

| Severity | Rule | File |
| high | java.sqli.jdbc-string-concat | src/main/java/com/acme/UserDao.java:42 |
...
Details: https://sast.internal/p/acme/api/scans/7f3c...
```

Inline comments are posted only for new findings with severity medium or above, up to 25 per MR. The rest are linked from the summary.

## Rate limiting

`scm-notifier` keeps a token bucket per SCM installation. On HTTP 403/429 with `Retry-After`, it requeues the message with that delay. GitHub secondary rate limits are handled by limiting concurrent writes per installation to 1.

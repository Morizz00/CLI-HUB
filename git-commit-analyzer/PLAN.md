## Git Commit Analyzer – Productization Plan

- **Form**: CLI-first (+ optional GitHub App/dashboard)
- **Why**: Quick local insights fit CLI; portfolio demo benefits from a small dashboard that ingests webhooks.

### MVP Scope
- **CLI**: Analyze recent N commits: diffs, churn, message quality, scope tags; output JSON and table.
- **Rules**: Conventional commits check; PR-size risk flags; file-type heatmap.

### App (optional)
- Minimal Next.js dashboard: connect repo via GitHub OAuth; ingest webhook events to DynamoDB; show trends per repo.


### Stack
- **CLI**: Go + `go-git` or shell out to git.
- **Service**: Go API for webhook ingest; Rust for diff stats (optional); Python notebook for trend plots (exported as images).
- **UI**: Next.js + Tremor/shadcn.
- **Storage**: DynamoDB for events, S3 for static assets.

### AWS
- API Gateway + Lambda for webhook receiver; S3 + CloudFront for dashboard.
- EventBridge scheduled aggregation (daily).

### Milestones
1) Strong CLI JSON output + conventional commit lints.
2) GitHub Action to run per-PR and post comment.
3) Webhook receiver + dashboard basic charts.
4) Trend aggregation jobs + repo comparison.


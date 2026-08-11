## Budget Tracker – Productization Plan

- **Form**: App (+ keep CLI)
- **Why**: Personal finance benefits from charts, history, and mobile-friendly UI. Keep the existing `cobra` CLI for quick entry/import/export; add a small web app for insights.

### MVP Scope
- **Core**: Transactions (income/expense), categories, monthly budgets, summaries (per month/category), CSV import/export.
- **Data model**: Users → Accounts → Transactions (amount, currency, category, notes, tags, date).
- **Auth**: Email/password (Cognito hosted UI) or passwordless magic link (SES).

### Enhancements
- Recurring transactions, envelopes, savings goals, multi-currency, tags, quick-add hotkeys.
- Reports: cash flow, burn rate, top categories, trendlines.
- Backups: nightly CSV/JSON to S3; one-click restore.
- CLI parity: `budget add/list/summary/export`, “sync” to push/pull with server.

### Stack
- **Backend**: Go (Echo/Fiber/Chi) for API. Optional Rust micro for CSV parsing and category auto-detection (via WASM or gRPC).
- **Storage**: DynamoDB (Free-tier friendly) or SQLite (Litestream to S3). Start with DynamoDB for server, local SQLite for CLI.
- **Frontend**: Next.js (app router), Tailwind, shadcn/ui.
- **Background**: AWS Lambda (daily reports, backups), EventBridge schedule.

### AWS (free/credits)
- API Gateway + Lambda for API or ECS Fargate single task (if credits).
- DynamoDB (on-demand, autoscale to 0). S3 for static Next.js export and backups.
- CloudFront in front of S3 (optional), Cognito for auth, SES (sandbox) for magic links.

### Milestones
1) Standalone API (transactions, categories, budgets) + DynamoDB.
2) Next.js UI: add/list/filter transactions; monthly summary.
3) CLI “sync” with auth token; CSV import/export compatible with app.
4) Reports + scheduled email (SES) + S3 backups.
5) Polishing: PWA installability, dark mode, profile/settings.

### Repo/Code Tasks
- Extract shared models into `internal/domain`.
- Add OpenAPI spec; generate TS client for Next.js.
- Add `Makefile`/`Taskfile`, GitHub Actions (lint/test/build), IaC (Terraform CDKTF).

### Stretch
- ML/Python notebook for spend categorization suggestions; batch via Lambda.
- Rust/WASM transaction importer for large CSVs in-browser (Next.js worker).


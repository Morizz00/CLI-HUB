# CLI-HUB

A collection of small Go CLI tools.

## Tools

| Tool | Description |
|---|---|
| [budget-tracker](budget-tracker) | Cobra CLI for tracking income/expenses — categories, monthly budgets, CSV import/export. |
| [codebase-analyzer](codebase-analyzer) | Analyzes a codebase and reports code statistics. |
| [git-commit-analyzer](git-commit-analyzer) | Analyzes a git repository's commit history. |
| [go-reminder](go-reminder) | Schedules reminders with notifications. |
| [go-stock-scraper](go-stock-scraper) | Fetches stock market data. |
| [website-status-checker](website-status-checker) | Checks website availability/uptime. |

Each tool is self-contained with its own `go.mod`. A couple also have
their own `README.md` with usage instructions — check the tool's own
directory for specifics.

## Layout

This is a flat monorepo — each top-level directory is an independent Go
module, not a workspace. Build/run each tool from inside its own directory:

```bash
cd <tool-name>
go run .
```

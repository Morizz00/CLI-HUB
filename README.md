# CLI-HUB

A collection of small Go CLI tools and companion web apps, plus a unified
web interface for running them all from one place.

## Tools

| Tool | Description |
|---|---|
| [budget-tracker](budget-tracker) | Cobra CLI for tracking income/expenses — categories, monthly budgets, CSV import/export. |
| [codebase-analyzer](codebase-analyzer) | Analyzes a codebase and reports code statistics. |
| [git-commit-analyzer](git-commit-analyzer) | Analyzes a git repository's commit history. |
| [go-reminder](go-reminder) | Schedules reminders with notifications. |
| [go-stock-scraper](go-stock-scraper) | Fetches stock market data. |
| [leet-helper](leet-helper) | Web app that generates LeetCode problem solutions in 19+ languages via AI (OpenRouter/Claude). |
| [Quiz-App](Quiz-App) | Interactive quiz app — imports CSV quizzes, runs a timed quiz with scoring; CLI and web modes. |
| [website-status-checker](website-status-checker) | Checks website availability/uptime. |
| [cli-web-interface](cli-web-interface) | Web-based terminal that provides browser access to all of the above tools in one place. |

Each tool is self-contained with its own `go.mod`. Most have a `PLAN.md`
describing their roadmap toward a fuller app version; a couple also have
their own `README.md` with usage instructions — check the tool's own
directory for specifics.

## Layout

This is a flat monorepo — each top-level directory is an independent Go
module, not a workspace. Build/run each tool from inside its own directory:

```bash
cd <tool-name>
go run .
```

## Note

[forge-cli](forge-cli) also lives in this directory but is **not** part of
this repo yet — it has its own git history pending a separate decision on
where it's hosted.

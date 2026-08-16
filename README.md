# heatgit

<img width="1322" height="714" alt="Screenshot From 2026-05-08 23-54-58" src="https://github.com/user-attachments/assets/2b7ef88c-b3a0-4c45-93bd-db76182aafd8" />

---

`heatgit` is a local Git contribution CLI that scans repositories on your machine and renders a terminal heatmap.

Built with Bubble Tea v2: model composition across three phases (`ScanModel -> StatsModel -> DashboardModel`), async `tea.Cmd` fan-out for concurrent per-repo commit counting, and streaming `repoStreamMsg` for live repo discovery.

## Features
- Scans folders and saves discovered Git repos locally.
- Counts commits by one or more author emails.
- Shows all-time local commit total.
- Shows selected date-range commits with a GitHub-style terminal heatmap.

## Install

### Option 1: Go install
```bash
go install github.com/hazelmayank/heatgit@latest
```

### Option 2: Prebuilt binaries
Download the binary for your OS from GitHub Releases.

## Quick start
```bash
# 1) scan your workspace once
heatgit scan ~/projects

# 2) show stats for one or more emails
heatgit stats --email you@example.com
heatgit stats --email you@example.com,alt@example.com --months 12

# 3) custom date range
heatgit stats --email you@example.com --since 2025-01-01 --until 2025-12-31
```

## Commands

### `scan`
```bash
heatgit scan <path>
```
Finds Git repositories recursively and stores them in `~/.heatgit`.

### `stats`
```bash
heatgit stats --email <email[,email2,...]> [--months 6] [--since YYYY-MM-DD] [--until YYYY-MM-DD]
```

Flags:
- `--email` one or more emails (repeat flag or comma-separated).
- `--months` trailing range length when `--since` is not provided. Default: `6`.
- `--since` start date (inclusive), format `YYYY-MM-DD`.
- `--until` end date (inclusive), format `YYYY-MM-DD`. Default: today.

## License
MIT

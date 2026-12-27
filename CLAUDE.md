# agent-dev-lab

A Go experiment repo that measures waiting in the verification loop. The purpose is in `README.md`.
The questions, completion criteria and plan are in `PLAN.md`.

## Commands

```bash
go vet ./...
go test ./...
go run ./cmd/lab seed-all   # start MySQL with compose and time the seeding of all scenes with the config.toml settings
go run ./cmd/lab down       # stop MySQL and delete the volume
```

## 検証手段

Run `go vet` and `go test` as above. CI runs the same two. Tests do not use MySQL.
To verify changes to seeding or measurement, create a config with a small number of scenes in a temporary directory outside the repo and run it with `-config`.

## Architecture notes

- Each SQL run starts a mysql client with `docker compose exec` (`internal/dbx`). This startup cost is the source of the "wait proportional to the number of scenes" we want to measure, so never change it to a persistent driver connection
- Scenes are generated deterministically from the seed in `config.toml` (`internal/scene`). Do not store generated scenes as files
- Raw data is appended to CSV files in `results/raw/`. Keep aggregates reproducible from the raw data, and do not rewrite raw data

## What not to include

Do not put terms, data or connection details from a real business domain in code, scenes or documents. Build scenes in a neutral domain (events and reservations).

## Workflow

When you need a branch, create it as a worktree, and open a PR. Keep remaining work in `issues/`, one file per item, and move it to `issues/done/` when finished.

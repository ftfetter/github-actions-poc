# go-hello

A minimal Go HTTP server that responds with "Hello World!" and the current time on port `8080`, packaged as a multi-stage Docker image (`golang:1.26-alpine` builder → `scratch` runtime).

## CI/CD Overview

The repository uses GitHub Actions with a three-workflow setup:

- **`main.yml`** — the orchestrator ("CI"). Defines when the pipeline runs and coordinates the two reusable workflows below.
- **`go.yml`** — reusable validation workflow (linting, security, tests).
- **`docker.yml`** — reusable container build workflow (validate, build, push to Docker Hub).

```
push/PR ──► main.yml ──► go.yml (validation)
                          └─(needs)─► docker.yml (build & push)   [push only]
```

## Triggers

| Event            | Branch         | Runs |
|------------------|----------------|------|
| push             | `feature/**`   | Validation only |
| push             | `develop`      | Validation + build/push (`release_candidate` tag) |
| push             | `main`         | Validation + build/push (`production` tag) |
| pull_request     | `develop`/`main` | Validation only |

## Workflows

### `main.yml` — CI (orchestrator)
Triggered on pushes to `feature/**`, `develop`, and `main`, and on pull requests targeting `develop` or `main`. Contains three jobs:

| Job                    | Condition                     | Runs |
|------------------------|-------------------------------|------|
| `validation`           | always (all triggers)         | Calls reusable `go.yml` |
| `compilation_develop`  | push to `develop`             | Calls `docker.yml` (tag `release_candidate`) |
| `compilation_production` | push to `main`              | Calls `docker.yml` (tag `production`) |

The `compilation_*` jobs run only on push (never on PRs) and wait for `validation` to succeed. Both pass `DOCKER_HUB_USERNAME` / `DOCKER_HUB_TOKEN` as secrets to `docker.yml`.

### `go.yml` — Validation (reusable, `workflow_call`)
Runs three parallel jobs on `ubuntu-latest`:

- **`linter`** — runs `golangci-lint` v2.12.
- **`security`** — runs the `gosec` security scanner across `./...`.
- **`tests`** — installs dependencies and runs `go test -v -race -coverprofile=coverage.out -covermode=atomic ./...`.

### `docker.yml` — Build & Push (reusable, `workflow_call`)

| Input | Type | Default | Required |
|-------|------|---------|----------|
| `deploy_version` | string | `release_candidate` | no |

| Secret | Required |
|--------|----------|
| `dockerhub_username` | yes |
| `dockerhub_token` | yes |

Steps: checkout → login to Docker Hub → set up Buildx → validate build configuration (`build-push-action` `call: check`) → build and push using `./Dockerfile`, tagged as `<repository>:<deploy_version>`.

## Required Secrets

Configure these in the repository settings (Settings → Secrets and variables → Actions):

- `DOCKER_HUB_USERNAME` — Docker Hub username.
- `DOCKER_HUB_TOKEN` — Docker Hub access token (used instead of a password).

> Note: these are only needed when pushing to `develop`/`main` (the build jobs). Validation-only runs do not require them.

## Local Development

```sh
# Run tests
go test ./...

# Build and run the image locally
docker build -t go-hello .
docker run -p 8080:8080 go-hello
```

# appdeploy-cli

[![CI status](https://github.com/jbazydlo/appdeploy-cli/actions/workflows/appdeploy-ci.yaml/badge.svg)](https://github.com/jbazydlo/appdeploy-cli/actions/workflows/appdeploy-ci.yaml)

`appdeploy` is a command-line tool that deploys applications to Kubernetes from a declarative YAML configuration file — pre-deploy checks, Helm deployment, and post-deploy verification in one command.

> **Status:** early development. Project scaffolding and CI pipeline are in place; deployment commands are being built.

## Prerequisites

- Go 1.26

## Build

```bash
make build
./appdeploy --help
```

## Test

```bash
make test
```

## Repository layout

```
cmd/appdeploy/    # CLI entry point
internal/         # business logic (config parsing, helm, hooks)
.github/          # CI pipeline (build, test, vet, lint)
```

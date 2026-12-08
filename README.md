# Laravel Go AI Workflow Automation

A framework exploration using the official [Laravel Go skeleton](https://github.com/laravel/go) and a concurrent request-routing prototype.

[![CI](https://github.com/HardikPaghdar/laravel-go-ai-workflow-automation/actions/workflows/ci.yml/badge.svg)](https://github.com/HardikPaghdar/laravel-go-ai-workflow-automation/actions)

## Business case

Route synthetic billing, support and general requests to departments, flag urgent requests and prepare human-review candidates. See [case study](docs/case-study.md).

![Architecture](docs/architecture.svg)

## Run locally

Requires Go 1.27 and access to go.laravel.com v0.2.0.

```bash
git clone https://github.com/HardikPaghdar/laravel-go-ai-workflow-automation.git
cd laravel-go-ai-workflow-automation
go mod tidy
go test -race ./...
APP_ENV=local APP_DEBUG=true APP_KEY=base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA= APP_HOST=127.0.0.1 APP_PORT=8000 go run . serve
```

Public example key is for local development only. In a second terminal:

```bash
curl -fsS http://127.0.0.1:8000/api/version
curl -fsS http://127.0.0.1:8000/api/workflows
```

Expected first record:

```json
{"id":"REQ-101","department":"finance","priority":"high","status":"pending_review"}
```

## Implementation

- main.go: Laravel API routing
- workflow.go: bounded four-worker goroutine pool; stable output order
- workflow_test.go: routing and empty-batch checks
- .github/workflows/ci.yml: race tests, build and HTTP smoke tests

## Scope

Deterministic keyword classification of fixed synthetic fixtures, not live LLM processing. No external execution, durable queue, actual approval endpoint, retry engine, dashboard or persistence. CI is configured; check the latest run for validation. No performance claims.

## Related work

[Laravel Rust document processing](https://github.com/HardikPaghdar/laravel-rust-ai-document-processing) · [Agent governance](https://github.com/HardikPaghdar/ai-agent-sandbox-governance)

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This repo is a workspace for agentic AI experiments. Currently contains `points-api/` — a Go REST API for a simple point management system (EC site loyalty points).

## points-api

### Commands

```bash
cd points-api

# Run
go run main.go

# Build
go build ./...

# Vet
go vet ./...
```

Requires Go 1.22+. No external dependencies.

### Architecture

Three-layer structure with unidirectional dependencies:

```
handler → store → model
```

- **`model/`** — Plain data structs only (`PointHistory`). No logic, no imports from other internal packages.
- **`store/`** — In-memory state (`sync.RWMutex` + `map`). Owns all business rules (balance check, UUID generation, history append).
- **`handler/`** — HTTP input/output only. Decodes JSON, validates request fields, delegates to store, encodes response.
- **`main.go`** — Wires the layers together and registers routes using Go 1.22 enhanced `ServeMux` patterns (`METHOD /path/{param}`).

### API Routes

| Method | Path | Description |
|---|---|---|
| `POST` | `/users/{userId}/points/add` | Grant points |
| `POST` | `/users/{userId}/points/use` | Use points (422 if insufficient) |
| `GET` | `/users/{userId}/points/balance` | Get current balance |
| `GET` | `/users/{userId}/points/history` | Get point history |

### Design Constraints

- In-memory only — data resets on restart
- No auth, no persistence, no idempotency
- Business logic lives in `store`, not `handler`
- `store.ErrInsufficientBalance` is the only domain error; handlers map it to HTTP status

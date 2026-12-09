# IdeaLens AI

AI-powered knowledge discovery and research app for talks.
Search talks, watch them through the official embed, read transcripts where permitted,
and (from Phase 2) ask questions answered from the source material with citations.

**Status:** Phase 1, Milestone 1 (foundation) complete.

## Tech stack

| Part | Technology |
|---|---|
| Web app | React, TypeScript, Vite |
| API | Go (standard library `net/http`) |
| Database | PostgreSQL (from M2) |
| AI service | Python, FastAPI (from Phase 2) |

## Project structure

```text
idealens-ai/
├── frontend/web/      React + Vite web app
├── backend/go-api/    Go REST API
└── docs/              Architecture and decision records
```

## Prerequisites

- Node.js 20 or later
- Go 1.22 or later

## Run locally

**Web app** (http://localhost:5173):

```bash
cd frontend/web
npm install
npm run dev
```

**Go API** (http://localhost:8080):

```bash
cd backend/go-api
go run ./cmd/api
```

Check the API is up:

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

## Documentation

- [Architecture & delivery plan](docs/architecture.md)
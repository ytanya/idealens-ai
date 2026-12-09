# IdeaLens AI — Project Architecture & Delivery Plan

**Document status:** Updated (review changes applied)
**Architecture decision:** React + TypeScript + Vite for the web frontend
**Primary backend:** Go REST API
**AI backend:** Python + FastAPI (introduced in Phase 2)

---

## 1. Project vision

IdeaLens AI is an AI-powered knowledge discovery and research application built around talks and other authorized learning content.

A user can:

1. Discover talks by topic or keyword.
2. View talk details and watch videos through the official provider embed.
3. Read transcripts when they are lawfully available for the intended use.
4. Ask questions about one talk or across multiple talks.
5. Receive answers grounded in source material, with citations.
6. Conduct deeper research and generate structured reports.

The project is also a portfolio application demonstrating backend engineering, Go, Python/LLM integration, API design, data engineering, cloud infrastructure, and AI workflow orchestration.

**Committed scope:** Phases 1 and 2. Each ends in a finished, demonstrable portfolio piece (see section 5). Phases 3–6 are a roadmap. They are not committed until Phase 2 is finished and they are given acceptance criteria.

## 2. Architecture principles

- **API-first:** the Go API is the stable application backend consumed by web, mobile and MCP clients. No client calls the Python AI service directly.
- **Separate application and AI responsibilities:** Go owns core product capabilities; Python owns AI processing and workflows.
- **Incremental delivery:** the full diagram is the target architecture. Only build components required by the current phase.
- **Source-grounded AI:** AI answers should be traceable to authorized source material.
- **Provider boundaries:** external content providers are accessed through adapters, not embedded throughout the application.
- **Avoid premature microservices:** start with a focused Go API and add the Python AI service when Phase 2 begins.
- **Security and permissions:** protect user data, credentials, transcripts, and research outputs.
- **Content rights:** use authorized metadata and official video embeds. Do not download or re-host provider videos. Content permissions are stored as explicit flags that default to "not allowed", and every downstream step checks them. Keep source URLs and permissions/provenance metadata.
- **Decide before you build on it:** content rights and service contracts are settled at decision gates (section 5) before the work that depends on them starts.

## 3. Full target architecture

### Phase color legend

| Color | Phase | Scope |
|---|---|---|
| 🟩 Green | Phase 1 | Web MVP, Go API, PostgreSQL, authorized content metadata, Docker Compose |
| 🟦 Blue | Phase 2 | Python AI service, transcript ingestion, embeddings, RAG, LangChain, LangGraph, library & conversations |
| 🟪 Purple | Phase 3 (roadmap) | Guardrails, CrewAI, Deep Agents, research studio, report generation and storage |
| ⬜ Grey | Phases 4–6 (roadmap) | MCP (4), production infrastructure and CI/CD (5), mobile (6) |

```mermaid
flowchart TB
    USER["User"]

    subgraph CLIENT["CLIENT LAYER"]
        WEB["Web App<br/>React + TypeScript + Vite<br/>PHASE 1"]
        MOBILE["Mobile App<br/>React Native + Expo<br/>PHASE 6"]
    end

    subgraph GOAPI["GO BACKEND — MAIN APPLICATION API"]
        GO["Go REST API<br/>PHASE 1"]
        AUTH["Authentication & Authorization<br/>PHASE 1: approach decided before M3"]
        TALK["Talk Search & Details<br/>PHASE 1"]
        LIBRARY["Library & Conversations<br/>PHASE 2"]
        RESEARCH["Research Job Management<br/>PHASE 3"]
    end

    subgraph CONTENT["CONTENT PROVIDER INTEGRATION"]
        TED["Authorized Metadata Provider<br/>chosen at Gate 1<br/>PHASE 1"]
        EMBED["Official Provider Video Embed<br/>PHASE 1"]
        TRANSCRIPT["Authorized Transcript Access<br/>PHASE 1: availability and permission flags"]
    end

    subgraph DATA["DATA LAYER"]
        PG[("PostgreSQL<br/>PHASE 1")]
        VECTOR[("pgvector<br/>PHASE 2")]
        OBJECT[("Object Storage<br/>PHASE 3: report files")]
        REDIS[("Redis<br/>PHASE 5, only if needed")]
    end

    subgraph AI["PYTHON AI BACKEND — FASTAPI"]
        FASTAPI["Python FastAPI AI Service<br/>PHASE 2"]
        INGEST["Transcript Ingestion, Cleaning & Chunking<br/>PHASE 2"]
        EMBEDDING["Embedding Generation<br/>PHASE 2"]
        RAG["RAG Retrieval Pipeline — LangChain<br/>PHASE 2"]
        LANGGRAPH["LangGraph Workflow Orchestrator<br/>PHASE 2"]
        ANSWER["Grounded Answers & Citations<br/>PHASE 2"]
        GUARD["Guardrails & Output Validation<br/>PHASE 3"]
        CREW["CrewAI — fixed research, analysis, report pipeline<br/>PHASE 3"]
        DEEP["Deep Agents — open-ended research<br/>PHASE 3"]
        STUDIO["Research Studio & Report Generation<br/>PHASE 3"]
    end

    subgraph MCP["MCP INTEGRATION"]
        MCPSERVER["IdeaLens MCP Server<br/>PHASE 4"]
        MCPTOOLS["Search Talks · Get Details · Get Transcript<br/>Semantic Search · Ask IdeaLens<br/>PHASE 4"]
        EXTERNAL["External MCP Clients<br/>PHASE 4"]
    end

    subgraph OPS["DEPLOYMENT & OPERATIONS"]
        DOCKER["Docker & Docker Compose<br/>PHASE 1"]
        CICD["CI/CD Pipeline<br/>PHASE 5"]
        K8S["Kubernetes<br/>PHASE 5"]
        TF["Terraform<br/>PHASE 5"]
        CLOUD["AWS or Azure<br/>PHASE 5"]
        OBS["Logs · Metrics · Traces<br/>PHASE 5"]
    end

    USER --> WEB
    USER --> MOBILE
    WEB --> GO
    MOBILE --> GO

    GO --> AUTH
    GO --> TALK
    GO --> LIBRARY
    GO --> RESEARCH

    TALK --> TED
    TED --> PG
    TED --> EMBED
    TED --> TRANSCRIPT
    TRANSCRIPT --> PG
    GO --> PG

    PG -.->|"authorized transcripts only, contract set at Gate 2"| INGEST
    INGEST --> EMBEDDING
    EMBEDDING --> VECTOR

    GO -->|"AI requests"| FASTAPI
    FASTAPI --> LANGGRAPH
    LANGGRAPH --> RAG
    RAG --> VECTOR
    RAG --> ANSWER
    ANSWER -->|"response to Go"| FASTAPI
    GUARD -.->|"Phase 3: validates answers"| ANSWER

    LANGGRAPH --> CREW
    LANGGRAPH --> DEEP
    CREW --> STUDIO
    DEEP --> STUDIO
    STUDIO --> OBJECT
    GO --> OBJECT
    GO --> REDIS

    EXTERNAL --> MCPSERVER
    MCPSERVER --> MCPTOOLS
    MCPTOOLS --> GO

    DOCKER --> GO
    DOCKER --> PG
    CICD --> DOCKER
    TF --> K8S
    K8S --> CLOUD
    CLOUD --> OBS

    classDef p1 fill:#D1FAE5,stroke:#059669,color:#064E3B,stroke-width:2px
    classDef p2 fill:#DBEAFE,stroke:#2563EB,color:#1E3A8A,stroke-width:2px
    classDef p3 fill:#F3E8FF,stroke:#9333EA,color:#581C87,stroke-width:2px
    classDef later fill:#E5E7EB,stroke:#6B7280,color:#374151,stroke-width:1px

    class WEB,GO,AUTH,TALK,TED,EMBED,TRANSCRIPT,PG,DOCKER p1
    class FASTAPI,INGEST,EMBEDDING,RAG,LANGGRAPH,ANSWER,VECTOR,LIBRARY p2
    class GUARD,CREW,DEEP,STUDIO,RESEARCH,OBJECT p3
    class MOBILE,REDIS,MCPSERVER,MCPTOOLS,EXTERNAL,CICD,K8S,TF,CLOUD,OBS later
```

**Diagram notes:**

- In Phase 1, the Go API records transcript availability and permission flags. Ingestion, chunking and indexing are Phase 2 work. They only read transcripts whose flags allow storage, indexing and LLM use. The dashed PostgreSQL → ingestion edge is the proposed default. The final Go ↔ Python contract (push or pull, and who writes to pgvector) is fixed at Gate 2.
- AI answers always return to clients through Go. In Phase 2 the answer goes back through FastAPI to Go. From Phase 3, guardrails validate answers before they are returned.
- MCP tools call the Go API only, so authentication and permission checks always apply.

## 4. Technology stack

| Layer | Technology | Introduced |
|---|---|---|
| Web frontend | React, TypeScript, Vite | Phase 1 |
| Web routing | React Router (if needed) | Phase 1 |
| Main backend | Go, REST API | Phase 1 |
| Database | PostgreSQL | Phase 1 |
| Go database driver | pgx | Phase 1 |
| Schema migrations | golang-migrate or equivalent | Phase 1 |
| Local environment | Docker, Docker Compose | Phase 1 |
| API contract | OpenAPI | Phase 1 |
| AI service | Python, FastAPI | Phase 2 |
| LLM/retrieval integrations | LangChain | Phase 2 |
| Workflow orchestration | LangGraph | Phase 2 |
| Vector search | pgvector | Phase 2 |
| Embeddings | Select an embedding model after evaluating quality, cost, and deployment constraints | Phase 2 |
| AI validation | Guardrails, Pydantic, custom validation | Phase 3 |
| Agent collaboration | CrewAI | Phase 3 |
| Long-running research | Deep Agents | Phase 3 |
| Object storage | S3 or Azure Blob (local equivalent in development) | Phase 3 |
| AI tool interoperability | MCP server | Phase 4 |
| Cloud | AWS or Azure (choose one initially) | Phase 5 |
| Containers | Docker | Phase 1 |
| Container orchestration | Kubernetes | Phase 5 |
| Infrastructure as code | Terraform | Phase 5 |
| CI/CD | To be chosen | Phase 5 |
| Cache | Redis, only if a measured need appears | Phase 5 |
| Mobile | React Native, Expo | Phase 6 |

### Technology responsibility boundaries

- **Go API:** users, authentication, talk search and details, source metadata, content permission flags, library, conversations, API contracts, and research-job lifecycle. It is the only entry point for web, mobile and MCP clients.
- **Python AI service:** ingestion pipelines, embeddings, retrieval, LLM calls, AI workflows, agent execution, and answer generation. Called only by the Go API.
- **PostgreSQL:** application records and relational data. pgvector is added when Phase 2 starts. Which service owns the pgvector tables and their migrations is decided at Gate 2.
- **LangGraph:** the single top-level orchestrator for AI workflows. It calls CrewAI or Deep Agents as one step of a workflow. They never call each other.
- **CrewAI:** a fixed pipeline whose steps are known in advance (research → analysis → report). For example, it produces a structured report on a set of talks the user selected.
- **Deep Agents:** open-ended research where the steps are not known in advance. The agent decides which talks to search and creates its own sub-tasks. For example, it can answer "how has thinking on X changed across talks?"
- **MCP:** exposes stable IdeaLens capabilities to external MCP-compatible clients through the Go API. Internal services do not call their own MCP server for ordinary function calls.

CrewAI and Deep Agents handle different kinds of job, not bigger and smaller versions of the same job. If a research request could go to either, it goes to CrewAI. Deep Agents is used only when the steps cannot be listed in advance.

## 5. Phase delivery plan

### Decision gates

| Gate | Must be done before | What it decides | Evidence |
|---|---|---|---|
| **Gate 1: Content provider & rights** | M2 (database design) | Which provider or corpus is used. Two separate answers: (a) may we show metadata and embed videos? (b) may we store transcripts, index them, and send them to an LLM? Plus a named fallback corpus. | `docs/decisions/0001-content-provider.md` committed |
| **Gate 2: AI readiness** | Phase 2 | Transcript store/index/LLM-use rights confirmed for the chosen corpus. Go ↔ Python contract written (push or pull, request/response shapes, who owns pgvector tables and migrations). | Decision record and contract committed |

Test fixtures are fine for engineering tests, but they never count as passing a gate. If no available corpus allows transcript indexing and LLM use, Phase 2 must change its corpus or be redefined before it starts.

### Phase 1 — Web MVP + Go Backend

**Goal:** deliver a working web application for discovering and viewing talks.

Scope:

- Pass Gate 1 (content provider and rights decision) before database design.
- Create the monorepo and development environment.
- Build the React + TypeScript + Vite web application.
- Build the Go REST API.
- Decide the authentication approach, and whether sign-in is needed in Phase 1, before M3.
- Add PostgreSQL and database migrations.
- Define internal talk and transcript metadata models, including explicit permission flags.
- Implement the provider adapter for the provider chosen at Gate 1.
- Search and browse talks.
- Display talk details and official provider video embeds.
- Display transcript availability and authorized transcript content when available.
- Add API validation, consistent errors, tests, and OpenAPI documentation.
- Run the application locally with Docker Compose.

Phase 1 does **not** include LLM answers, embeddings, vector search, multi-agent research, MCP, Kubernetes, Terraform, or mobile.

**Phase 1 acceptance criteria:**

1. A developer can start the local environment using documented instructions.
2. The web app loads and can call the Go API.
3. A user can search for talks using the provider chosen at Gate 1.
4. Search results map into IdeaLens's internal talk model.
5. A user can open a talk detail page.
6. The video is displayed through the official provider embed.
7. Transcript permissions are enforced. A request for a transcript the user may not see returns 403, and the web app shows it as unavailable. A talk without a transcript shows "no transcript". Both cases are covered by automated tests.
8. Go unit and integration tests pass.
9. Frontend tests and key Playwright end-to-end flows pass.
10. API and architecture documentation are committed.

**Phase 1 is finished when** all ten criteria pass, a new developer can run the app from the README, and the README shows a short demo (screenshots or a recording). At that point it stands on its own as a portfolio piece, even if no further phase is built.

### Phase 2 — RAG + AI

**Goal:** allow users to ask questions grounded in authorized transcript content.

**Entry condition:** Gate 2 passed.

Scope:

- Add Python FastAPI AI service.
- Build an ingestion pipeline for authorized transcripts.
- Clean and chunk transcript content.
- Generate embeddings.
- Add pgvector and vector similarity search.
- Implement retrieval-augmented generation with LangChain.
- Use LangGraph to orchestrate the question-answering workflow.
- Return answers with source/talk references and citations.
- Add library and conversation history (depends on the authentication decision).
- Evaluate retrieval quality, answer grounding, and failure cases.

**Phase 2 acceptance criteria:**

1. Only transcripts whose flags allow storage, indexing and LLM use are ingested. A contract test confirms that a talk with all flags false produces zero chunks, zero embeddings and zero LLM calls.
2. A user can ask a question about one talk, and about a set of talks, and receive an answer through the Go API.
3. Every answer cites the talks (and transcript positions) it used. When nothing relevant is found, the answer says so instead of guessing.
4. A small evaluation set (for example 20–30 questions with their expected source talks) is committed. Retrieval and grounding results are recorded in the docs.
5. The Go ↔ Python contract is documented and covered by tests.
6. The full stack, including the AI service, runs locally with Docker Compose.

**Phase 2 is finished when** all six criteria pass and the README shows a demo of a grounded answer with citations. This is the main portfolio milestone.

### Roadmap (not committed)

Phases 3–6 describe the target direction. Each one gets its own acceptance criteria and a "finished" definition before it starts, and only after Phase 2 is finished.

#### Phase 3 — Advanced AI Research

**Goal:** support deeper research across multiple talks.

Scope:

- Add input/output validation and guardrails.
- Define a fixed CrewAI pipeline for structured reports (research, analysis, report).
- Use Deep Agents only for open-ended research whose steps are not known in advance.
- Build Research Studio workflows.
- Compare themes and claims across multiple talks.
- Generate structured research reports.
- Store and retrieve generated reports (object storage).

#### Phase 4 — MCP Integration

**Goal:** expose IdeaLens capabilities to external MCP-compatible clients.

Potential tools:

- `search_talks`
- `get_talk_details`
- `get_transcript`
- `semantic_search`
- `compare_talks`
- `ask_idealens`

All tools call the Go API, so authentication and content permissions always apply. Implement only tools backed by working, authorized application capabilities. Test with an external MCP client.

#### Phase 5 — Production Infrastructure

**Goal:** deploy and operate the application reliably.

Scope:

- Build production Docker images.
- Select AWS or Azure.
- Provision infrastructure using Terraform.
- Deploy services using Kubernetes.
- Configure managed PostgreSQL, object storage, and a cache only if needed.
- Set up CI/CD.
- Add structured logs, metrics, tracing, health checks, and alerting.
- Manage secrets, access control, backups, and deployment rollback.

#### Phase 6 — Mobile Application

**Goal:** provide a mobile client without rebuilding the backend.

Scope:

- Build a React Native + Expo application.
- Reuse the Go API (which calls the Python AI service).
- Implement secure token storage.
- Support pagination, network retries, and streaming where applicable.
- Build mobile-friendly talk discovery, video, transcript, chat, and research experiences.

## 6. Phase 1 repository structure

```text
idealens-ai/
├── frontend/
│   └── web/
│       ├── public/
│       ├── src/
│       │   ├── app/
│       │   ├── components/
│       │   ├── features/
│       │   │   └── talks/
│       │   ├── pages/
│       │   ├── services/
│       │   ├── types/
│       │   └── main.tsx
│       ├── package.json
│       └── vite.config.ts
│
├── backend/
│   └── go-api/
│       ├── cmd/
│       │   └── api/
│       │       └── main.go
│       ├── internal/
│       │   ├── config/
│       │   ├── domain/
│       │   ├── handler/
│       │   ├── provider/
│       │   ├── repository/
│       │   └── service/
│       ├── migrations/
│       ├── go.mod
│       └── go.sum
│
├── infrastructure/
│   └── docker/
│       └── docker-compose.yml
│
├── docs/
│   ├── architecture.md
│   ├── phase-1-plan.md
│   └── decisions/
│       └── 0001-content-provider.md
│
├── .env.example
├── .gitignore
└── README.md
```

This is the intended direction, not a demand to create every directory immediately. Add packages and folders when the implementation needs them. Keep the initial Go service small and understandable.

## 7. Phase 1 implementation milestones

| Milestone | Deliverable | Verification |
|---|---|---|
| **M0 — Gate 1: Content provider & rights** (runs in parallel with M1) | Read the provider's current official terms, contact the provider about access if needed, check at least one alternative source, and choose a fallback corpus. Record answers to (a) metadata and embeds and (b) store, index and LLM use separately. | `docs/decisions/0001-content-provider.md` committed. M2 does not start until it exists. |
| M1 — Foundation | Git repository, folder structure, Vite app, Go module | Both applications start locally |
| M2 — Database | PostgreSQL, schema (including transcript permission flags that default to false), migrations, repository connection | Migration and repository tests pass |
| M3 — Go API | HTTP server, health endpoint, service/repository boundaries, OpenAPI, authentication approach decided | API tests pass |
| M4 — Content integration | Provider adapter, talk search/details, embed URL, transcript permission handling | Adapter tests with fixtures, plus at least one test against the live provider or licensed dataset chosen at Gate 1 |
| M5 — Frontend | Explore, search results, talk detail, embed, transcript UI (including "unavailable" and "no transcript" states) | Frontend component tests pass |
| M6 — Integration | Connect web app to Go APIs; loading, empty, and error states | End-to-end flows pass |
| M7 — Quality and documentation | Automated tests, Docker Compose verification, README with demo, architecture docs | A new developer can run the project from the README |

## 8. Initial API direction

The following are proposed internal API routes. Final request/response schemas will be documented in OpenAPI during implementation.

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/health` | Service health |
| GET | `/api/v1/talks?q=...` | Search talks |
| GET | `/api/v1/talks/{id}` | Get talk details |
| GET | `/api/v1/talks/{id}/transcript` | Get transcript if available and authorized. Returns 403 when display is not permitted and 404 when no transcript exists. |

Use pagination for search results. Keep provider-specific identifiers and URLs in the provider/integration boundary and map them to stable internal IDs.

## 9. Key domain concepts for Phase 1

### Talk

A talk record should represent IdeaLens's internal view of a source talk. Likely fields include:

- Internal ID
- Provider name
- Provider talk ID
- Title
- Speaker or speakers
- Description
- Topic/tags
- Published or recorded date, if provided
- Duration, if provided
- Thumbnail URL, if permitted
- Official video/embed URL
- Canonical source URL
- Metadata synchronization timestamps

### Transcript metadata

Keep transcript content and transcript rights/provenance explicit. Likely fields include:

- Talk ID
- Availability status
- Source/provenance
- Language
- Permission flags, each defaulting to false:
  - `can_display`: may be shown to users
  - `can_store`: may be saved in IdeaLens's database
  - `can_index`: may be chunked and embedded
  - `can_llm_use`: may be sent to an LLM
- Permission evidence (link to the decision record or licence that grants the flags)
- Retrieval timestamp
- Content reference or stored content, only when `can_store` is true

Do not assume every talk has a transcript or that a transcript can be stored, indexed, or used with an LLM. Every step that touches transcript content checks the matching flag.

## 10. Engineering workflow

For each milestone:

1. Agree on the requirement and acceptance criteria.
2. Review the proposed design and data flow.
3. Implement a small vertical slice.
4. Add tests alongside the implementation.
5. Run the application and inspect actual behavior.
6. Review code, error handling, and design trade-offs.
7. Update documentation and commit.
8. Move to the next milestone only when the current one is verified.

The project owner writes and understands the code. The technical mentor provides step-by-step guidance, design reviews, debugging help, and interview-level explanations.

## 11. Current decisions and open items

### Confirmed

- Project name: IdeaLens AI.
- Monorepo: frontend and backend in one repository.
- Web frontend: **React + TypeScript + Vite**.
- Main backend: Go REST API.
- Primary database: PostgreSQL.
- Local development: Docker Compose.
- AI backend: Python + FastAPI, introduced in Phase 2.
- Mobile client: React Native + Expo, planned for Phase 6.
- Phase 1 starts with project foundation and does not include AI/RAG implementation.
- Committed scope is Phases 1 and 2. Phases 3–6 are a roadmap.
- All clients, including MCP, go through the Go API.
- Content permissions are stored as separate flags that default to false.

### To decide, with the point where it must be decided

| Decision | Decide by |
|---|---|
| Content provider, its access method and permitted uses, and a fallback corpus | Gate 1 (before M2) |
| Authentication approach and whether sign-in is required in Phase 1 | Before M3 |
| Exact PostgreSQL schema and migration tool | M2 |
| Transcript store/index/LLM-use rights for the chosen corpus | Gate 2 (before Phase 2) |
| Go ↔ Python contract and pgvector table ownership | Gate 2 (before Phase 2) |
| Embedding model and LLM provider | Start of Phase 2 |
| Whether to run basic CI (tests on every push) from Phase 1 instead of waiting for Phase 5 | Optional, any time |
| AWS or Azure | Phase 5 |
| CI/CD provider and deployment topology | Phase 5 |

Do not invent a TED API or assume transcript access. Verify the provider's current official documentation and terms before implementing that integration.

---

## Immediate next action

Run **M1 — Project Foundation** and **M0 — Gate 1** in parallel.

M1:

1. Create the `idealens-ai` GitHub repository.
2. Clone it locally.
3. Create the initial monorepo folders.
4. Initialize `frontend/web` using the Vite React TypeScript template.
5. Initialize `backend/go-api` as a Go module.
6. Verify that the frontend and Go application both run locally.

M0:

1. Read TED's current official terms and usage policy.
2. Contact TED about metadata and transcript access if the terms are unclear.
3. Check at least one alternative source and pick a fallback corpus.
4. Write and commit `docs/decisions/0001-content-provider.md`, answering (a) display/embed/metadata and (b) store/index/LLM use separately.

Move to **M2 — PostgreSQL database design** only when M1 is verified and the Gate 1 decision record is committed.

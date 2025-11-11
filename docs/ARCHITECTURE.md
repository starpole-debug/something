# SillyTavern-Lite Platform Architecture

## Overview
This project delivers a modular AI role chat platform inspired by SillyTavern but optimized for quick onboarding, social discovery, and creator enablement. The stack follows the requested Nuxt 2 + Go + Redis + PostgreSQL + pgvector architecture, with Docker-based orchestration for local development.

## High-Level Components
- **Nuxt 2 Frontend (`frontend/`)**: Provides the SPA/SSR experience with route-based modules for Discover, Search, Role Detail, Chat, Creator Studio, Community, Store, Notifications, and Admin tooling. Uses placeholder-driven configuration to align with the provided IA and the "project generation prompt" integration.
- **Go Backend (`backend/`)**: Exposes REST and SSE endpoints for catalog, search, chat orchestration, creator management, and system telemetry. Integrates with PostgreSQL/pgvector for structured and semantic data and Redis for caching/session state. Background workers handle vector indexing, analytics, and notification fan-out.
- **PostgreSQL + pgvector**: Stores relational entities (users, roles, sessions, analytics) and supports semantic search via `pgvector` embeddings.
- **Redis**: Used for ephemeral chat state, rate limiting, prefetch caches, and pub/sub for live updates.
- **Infrastructure (`infrastructure/`)**: Docker Compose, migrations, seed data, and environment provisioning scripts. Ties services together and provides local developer ergonomics.

## Service Interactions
1. Frontend invokes Go REST endpoints (JSON) for metadata, search, and configuration. SSR uses server middleware proxies.
2. Chat flows use SSE/WebSocket-style streaming from Go to Nuxt via `/api/chat/stream`.
3. Redis caches popular discover queries, stores session memory capsules, and coordinates background jobs.
4. PostgreSQL persists canonical data. pgvector enables similarity search for roles and RAG source retrieval.
5. Background workers consume Redis streams to keep embeddings synchronized and to generate digest notifications.

## Module Map
- `apps/web` (Nuxt entry) with composables: discovery, chat, creator, store.
- `apps/api` (Go) with modules: auth, catalog, chat, creator, admin, telemetry.
- `pkg/db` for PostgreSQL connectivity, migrations, and query helpers.
- `pkg/search` for vector search utilities and hybrid ranking.
- `pkg/cache` for Redis operations.
- `pkg/config` centralizes environment loading and runtime toggles: `enablePayments`, `enableChallenges`, `enableMultiAgent`, `enableModeration`, `enableInvite`.
- `jobs/` for async processing (embedding indexer, digest generator).

## Configuration & Placeholders
Front-end content shells honor placeholders like `{{APP_NAME}}`, `{{CHANNEL_RECOMMENDED}}`, `{{PREFILL_1}}`, `{{BADGE_RAG}}`, `{{PLAN_NAME_PREMIUM}}`, etc. Back-end configuration exposes these via `/api/config/ui`, letting content pipelines populate them without redeploying code.

## Data Flow Example: Discover → Chat
1. User hits Discover (`/`) and fetches featured roles via `/api/roles?channel={{CHANNEL_RECOMMENDED}}`.
2. Hover actions show prefill prompts (`{{PREFILL_1}}`, `{{PREFILL_2}}`). Selecting "Start Chat" posts to `/api/chat/sessions` which seeds Redis session cache and returns session ID.
3. Chat screen opens `/chat/{id}`; client subscribes to `/api/chat/stream/{id}` for responses. RAG uploads store metadata in PostgreSQL and push vector embeddings into pgvector.
4. Memory capsules persist to Redis (active) and PostgreSQL (long-term). Creator analytics aggregate asynchronously.

## Deployment Considerations
- Environment variables defined in `infrastructure/env/.env.example`.
- Docker Compose orchestrates services and networks for local dev.
- Production-ready deployment would leverage separate managed Postgres/Redis, containerized API/frontend, and object storage for uploads.

## Testing Strategy (Future Work)
- Frontend: Jest + Vue Test Utils for component logic, Cypress for key flows.
- Backend: Go test suites per package, integration tests using `dockertest` for Postgres/Redis, contract tests for API schemas.

## Next Steps
1. Scaffold Nuxt 2 application with route modules and placeholder-driven content.
2. Implement Go backend services, migrations, and domain models.
3. Provide Docker Compose and documentation for running the entire stack locally.

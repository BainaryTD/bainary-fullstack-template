# Architecture

The repository is a modular monolith. Backend domains live under `apps/api/internal/modules`; each domain owns its model, DTOs, repository, service, handler, and routes. Shared infrastructure lives under `internal`, while the frontend mirrors the same boundaries under `apps/web/src/features`.

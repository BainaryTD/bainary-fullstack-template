# Architecture

The repository is a modular monolith. Backend domains live under `backend/internal/modules`; each domain owns its model, DTOs, repository, service, handler, and routes. Shared infrastructure lives under `internal`, while the frontend mirrors the same boundaries under `frontend/src/features`.

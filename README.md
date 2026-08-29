# Bainary Fullstack Template

Public monorepo starter for a Next.js frontend and Go backend.

## Architecture

This is a domain-based modular monolith. Each backend domain is a self-contained block with its model, DTOs, repository, service, handler, and routes.

## Included modules

- Auth
- Users
- Workspaces
- Memberships
- Roles
- Permissions
- Audit logs

## Development

```bash
docker compose up -d postgres
cd apps/api && go run ./cmd/server
cd apps/web && npm install && npm run dev
```

API health: `http://localhost:8080/api/v1/health`
Frontend: `http://localhost:3000`

See [docs/architecture.md](docs/architecture.md) and [docs/permissions.md](docs/permissions.md).

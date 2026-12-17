# AaaG — Apps As A Gift

> A marketplace for personalized micro-apps. No code. Ready in minutes.

## Services

| Service | Tech | Port | Purpose |
|---------|------|------|------|
| `platform/` | Next.js 14 (TypeScript) | 3000 | Landing page, wizard, dashboard |
| `api/` | Go + Gin | 8080 | Orders, payments, app lifecycle |
| `ai-service/` | Python FastAPI | 8000 | Claude-powered content generation |
| `supabase/` | PostgreSQL | — | DB schema + migrations |
| `templates/` | Next.js (per template) | — | Pre-built micro-app templates |

## Quick Start

For detailed setup instructions for each service, see the service-specific README:

- **[platform/README.md](platform/README.md)** — Next.js platform setup
- **[api/README.md](api/README.md)** — Go API setup
- **[ai-service/README.md](ai-service/README.md)** — Python AI service setup

## Local Development

### Prerequisites

- Docker and docker-compose installed (see [docker.com](https://docs.docker.com/compose/install/))
- Node.js 18+ for platform development
- Go 1.21+ for API development
- Python 3.11+ for AI service development
- Anthropic API key (get one at [console.anthropic.com](https://console.anthropic.com))

### Using Docker Compose (Recommended)

The fastest way to run the entire stack locally is with `docker-compose`:

```bash
# 1. Set up environment variables
cp .env.example .env              # root-level secrets
cp ai-service/.env.example ai-service/.env  # add ANTHROPIC_API_KEY
cp api/.env.example api/.env      # add payment/database credentials
cp platform/.env.example platform/.env  # add Supabase URL and anon key

# 2. Start all services
docker-compose up

# 3. Access the stack
# Platform (Next.js):    http://localhost:3000
# Go API:                http://localhost:8080
# AI Service (FastAPI):  http://localhost:8000
# Supabase (PostgreSQL): localhost:5432
```

For first-time setup or troubleshooting, see [Local Development Detailed Setup](#local-development-detailed-setup) below.

### Manual Setup (Alternative)

If you prefer to run services individually:

```bash
# 1. AI Service (Python)
cd ai-service
cp .env.example .env    # add ANTHROPIC_API_KEY
pip install -r requirements.lock
uvicorn main:app --reload --port 8000

# 2. Go API (in another terminal)
cd api
cp .env.example .env    # see api/README.md for required keys
go mod tidy
go run ./cmd/server

# 3. Platform (Next.js, in another terminal)
cd platform
npm install
npm run dev

# 4. Database
# Create a Supabase project at supabase.com
# Run supabase/migrations/001_init.sql in the SQL editor
```

### Local Development Detailed Setup

#### Environment Variables

Create `.env` files for each service:

**Root `.env` (docker-compose secrets):**
```
SUPABASE_DB_PASSWORD=local_dev_password
ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}  # from Anthropic console
```

**ai-service/.env:**
```
ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
DATABASE_URL=postgresql://postgres:local_dev_password@supabase:5432/postgres
```

**api/.env:**
```
DATABASE_URL=postgresql://postgres:local_dev_password@supabase:5432/postgres
STRIPE_SECRET_KEY=sk_test_...  # from Stripe dashboard
AI_SERVICE_URL=http://localhost:8000
```

**platform/.env.local:**
```
NEXT_PUBLIC_SUPABASE_URL=http://localhost:54321
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
NEXT_PUBLIC_API_URL=http://localhost:8080
```

#### Verifying the Stack

Once docker-compose is running:

```bash
# Check API health
curl http://localhost:8080/health

# Check AI service health
curl http://localhost:8000/health

# Check platform
open http://localhost:3000

# Check database (via psql)
psql postgresql://postgres:local_dev_password@localhost:5432/postgres
```

## CI Pipeline

All code changes are gated by a three-job GitHub Actions matrix that runs on every PR and push to `main`. Each job must pass before merge is permitted.

### Jobs

| Job | Command | Runtime | Purpose |
|-----|---------|---------|----------|
| **npm test** | `npm ci && npm test` | Node.js 18+ | Lint and test platform (Next.js, TypeScript) |
| **go test** | `go test ./...` | Go 1.21+ | Test API (handlers, services, models) |
| **pytest** | `pytest` | Python 3.11+ | Test AI service (FastAPI, Claude integration) |

### Required Status Checks

Before a PR can merge to `main`:

1. ✓ All three jobs pass (green checkmarks)
2. ✓ At least one peer engineer approval
3. ✓ Branch is up to date with `main`
4. ✓ Operator review and approval (final gate)

### Running Tests Locally

Before pushing, run tests in your branch:

```bash
# Platform
cd platform
npm ci
npm test

# API
cd api
go test ./...

# AI Service
cd ai-service
pip install -r requirements.txt
pytest
```

## Branch Protection

All branches targeting `main` are protected by the following rules:

### Naming Convention

All feature branches must follow:
```
minions/<role>/<short-summary>
```

Examples:
- `minions/engineer/ci-github-actions`
- `minions/senior_engineer/payment-callback-fix`
- `minions/cloud_devops/docker-compose-skeleton`

**Direct commits to `main` or `master` are blocked server-side.**

### Merge Requirements

1. **Status Checks** — All CI jobs (npm test, go test, pytest) must pass
2. **Code Review** — At least one peer engineer approval required
3. **Up to Date** — Branch must be rebased on latest `main` before merge
4. **No Force Push** — Rewrites are blocked to preserve audit trail
5. **Operator Approval** — Final approval gate for all material changes

### No Direct Commits to main

If you attempt to push directly to `main`, the server rejects it:

```bash
# This will fail:
git push origin main

# Instead, create a branch:
git checkout -b minions/engineer/my-feature
git push origin minions/engineer/my-feature
# Then open a PR
```

### Decision Records

Material changes (features, bugs, dependencies, infrastructure, security, cost, team changes) require an approved Decision Record before work begins. See [CONTRIBUTING.md](CONTRIBUTING.md) for the submission process.

For more details, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Architecture

See [ARCHITECTURE.md](ARCHITECTURE.md) for:
- Three-service topology and data flow
- Inter-service request/response schemas
- Environment variable requirements
- Deployment architecture

## Build Order (MVP Phases)

- **Phase 0** — Landing page + waitlist (validate before building)
- **Phase 1** — Manual MVP: Google Form → you deploy by hand → Stripe payment link
- **Phase 2** — Automate: Go API + AI service + Vercel auto-deploy
- **Phase 3** — Full platform: dashboard, 4 templates, ProductHunt launch

## Current Sprint

See [SPRINT_N.md](SPRINT_N.md) for the current sprint plan: "Establish automated quality gates and close critical correctness gaps" — establishing CI infrastructure, auditing dependencies, and triaging technical debt.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for:
- Branch naming convention and PR process
- Code review standards and testing requirements
- TODO/FIXME triage framework and categorization rules
- Decision record submission for material changes

## Technical Debt

All TODO and FIXME annotations are tracked in the [triage framework](docs/TRIAGE_FRAMEWORK.md). The current triage report is available at [docs/TRIAGE_REPORT.md](docs/TRIAGE_REPORT.md) (generated during Sprint N).

P0 (critical) items in payment or AI generation paths are promoted to sprint bugs and prioritized above new features; see [CONTRIBUTING.md](CONTRIBUTING.md) for the triage process.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for:
- Branch naming convention and PR process
- Code review standards and testing requirements
- TODO/FIXME triage framework and categorization rules
- Decision record submission for material changes

<div align="center">

```
███╗   ██╗███████╗██╗  ██╗██╗   ██╗███████╗
████╗  ██║██╔════╝╚██╗██╔╝██║   ██║██╔════╝
██╔██╗ ██║█████╗   ╚███╔╝ ██║   ██║███████╗
██║╚██╗██║██╔══╝   ██╔██╗ ██║   ██║╚════██║
██║ ╚████║███████╗██╔╝ ██╗╚██████╔╝███████║
╚═╝  ╚═══╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝
```

**A secure execution runtime for AI-generated code**

*Sandboxed execution, policy enforcement, distributed coordination, usage-based billing, and full observability — built and proven end-to-end.*

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://golang.org)
[![Next.js](https://img.shields.io/badge/Next.js-15-black?logo=next.js)](https://nextjs.org)
[![Docker](https://img.shields.io/badge/Docker-required-2496ED?logo=docker&logoColor=white)](https://docker.com)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-336791?logo=postgresql&logoColor=white)](https://postgresql.org)
[![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)](https://redis.io)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-partial-326CE5?logo=kubernetes&logoColor=white)](https://kubernetes.io)
[![Tests](https://img.shields.io/badge/tests-18%20passing-brightgreen)]()
[![Stripe](https://img.shields.io/badge/Stripe-test%20mode-635BFF?logo=stripe&logoColor=white)](https://stripe.com)

[Quick Start](#local-setup) · [Architecture](#architecture) · [Monetization Blueprint](#monetization-blueprint) · [API Reference](#api-reference) · [Current Scope](#current-scope--what-actually-works)

</div>

---

## Table of Contents

- [What is NEXUS](#what-is-nexus)
- [The Problem](#the-problem)
- [The Solution](#the-solution)
- [Monetization Blueprint](#monetization-blueprint)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Core Features](#core-features)
- [Security Model](#security-model)
- [Observability](#observability)
- [Dashboard](#dashboard)
- [API Reference](#api-reference)
- [Current Scope — what actually works](#current-scope--what-actually-works)
- [Known Limitations](#known-limitations)
- [Future Scope](#future-scope)
- [Local Setup](#local-setup)
- [Testing](#testing)
- [Project Structure](#project-structure)
- [Contributing](#contributing)

---

## What is NEXUS

NEXUS is a secure, policy-driven runtime for executing AI-generated or otherwise untrusted code. It sits between "an agent wants to run something" and "code actually executing on a machine," enforcing hard boundaries the entire way through — sandboxed containers, per-agent-type policies, and a full audit trail, not prompt-level trust.

This is not a demo or a proof-of-concept README. Every capability listed under [Current Scope](#current-scope--what-actually-works) has been built, deployed against real infrastructure (Postgres, Redis, Docker, Stripe test mode, a local Kubernetes cluster), and verified against real requests — not just described.

## The Problem

AI agents increasingly need to *execute* code, not just generate it — running scripts, analyzing data, fixing bugs, calling shell commands. This creates real risk:

- AI-generated code is **untrusted by definition** — it can be wrong, unsafe, or adversarial.
- Serverless platforms (Lambda-style) are stateless, offer no persistent workspace, and have no AI-specific risk controls.
- Ad-hoc Docker scripts glued together by hand have no consistent policy, no observability, and no audit trail.

There was no clean, reusable layer for *"execute this, and only this, under these exact constraints, with a record of what happened."*

## The Solution

NEXUS provides a dedicated execution layer that:

1. Accepts a task from a human (via the dashboard/API) or an AI planner.
2. Validates it against a **policy engine** — different agent types get different allowed commands and resource limits.
3. Executes it inside an **isolated container** — seccomp-filtered, non-root, read-only root filesystem, no network by default.
4. Streams results back live, meters real CPU usage, and logs every decision to an audit trail.

No caller — human or AI — ever touches a container directly. This architectural rule, not a prompt instruction, is what makes NEXUS a security boundary.

---

## Monetization Blueprint

### Market friction

Any team letting AI agents execute code today faces a binary choice: give agents raw infrastructure access (dangerous, no isolation, no cost visibility) or build their own sandboxing/billing/observability layer from scratch (slow, expensive, easy to get wrong on the security side). NEXUS is that missing layer, sold as infrastructure rather than built in-house.

### Target cohort

- **AI product teams** shipping coding agents, autonomous background agents, or "run this for me" features who need execution isolation without building it themselves.
- **Platforms offering code-execution-as-a-feature** (notebooks, AI IDEs, automation tools) that need a metered, policy-safe backend rather than raw Docker access.
- **Internal platform/infra teams** at larger orgs who need auditable, policy-enforced sandboxes for AI workloads with real cost attribution per team.

### Revenue mechanics — how NEXUS actually captures value

NEXUS's monetization is not a bolt-on pricing page; it is wired directly into the execution path, which is what makes it defensible rather than aspirational:

1. **Every job execution is metered at the source.** `internal/runtime/exec/job_runner.go` reads Docker's cgroup CPU stats before and after each execution, producing a real `CPUSeconds` value — not an estimate, not wall-clock time. This is the same measurement discipline cloud providers use for compute billing, applied at the sandbox level.
2. **Usage rolls up per organization**, isolated by tenant, and is queryable live: `GET /v1/organizations/{orgID}/invoice` returns job count, total CPU-seconds, and computed cost for the current rolling 30-day window — no batch job, no delay.
3. **Rates are plan-tier-driven** via a single rate-card map (`internal/billing/rates.go`):

   | Tier | Rate | Positioning |
   |---|---|---|
   | Free | $0 / CPU-second | Metered but unbilled — onboarding, evaluation, low-volume use |
   | Pro | $0.05 / CPU-second | Usage-based, self-serve-ready pricing for teams past the evaluation stage |
   | Enterprise | $0.03 / CPU-second | Volume discount, positioned for higher-commitment accounts |

4. **Billing converts to real payment infrastructure, not a mocked number.** `POST /v1/organizations/{orgID}/invoice/charge` creates an actual Stripe customer invoice (verified live in Stripe test mode) from the computed usage — the path from "code ran in a sandbox" to "a real invoice exists in a payment processor" is fully wired, not simulated.

### Why usage-based, not flat subscription

A flat monthly fee is the wrong primitive for compute-heavy AI execution: a team running 10 heavy jobs a day and a team running 10,000 lightweight jobs a day have wildly different infrastructure costs, and a flat fee either overcharges the light user or loses money on the heavy one. Metering actual CPU-seconds means the pricing model's cost basis and NEXUS's own infrastructure cost basis move together — the same design principle covered under [Billing & Multi-tenancy](#billing) in the technical documentation, viewed here from the revenue side instead of the engineering side.

### Expansion and retention loop

- **Free tier is metered from day one** (not a separate, disconnected trial system) — a team's real usage pattern is already visible in their invoice before they ever pay, making the free-to-paid conversion conversation data-driven rather than a cold pitch.
- **Per-agent-type policies double as a natural upsell surface** — as teams need more agent types (data-agent, web-agent, security-agent) with distinct capabilities and higher resource ceilings, that maps cleanly onto tier upgrades without a separate feature-gating system to build.
- **Audit logs and RBAC are the enterprise-tier lever** — compliance-minded buyers pay for exactly the auditability NEXUS already produces as a byproduct of its security architecture, not as a separately-built "enterprise features" bolt-on.

### What's proven vs. what's the next monetization milestone

| Capability | Status |
|---|---|
| Real CPU-based usage metering | Proven — live, per-organization, per-job |
| Plan-tier rate card | Proven — free/pro/enterprise rates applied correctly |
| Live invoice computation | Proven — rolling 30-day window, verified math |
| Real Stripe customer + invoice creation | Proven — test-mode customer and invoice objects created and confirmed |
| Stripe webhook (payment confirmation → status update) | Not yet built — invoices are created but payment completion isn't listened for |
| Self-serve plan tier upgrade flow | Not yet built — tier changes are currently a manual/backend operation |
| Persisted invoice history (vs. live rolling window) | Not yet built — the current invoice endpoint computes on demand, it does not store a dated ledger |

This section is deliberately held to the same evidentiary standard as the rest of this README: every mechanism described above is wired into working code and has been independently verified, not projected.

---

## Architecture

NEXUS separates every request into three worlds, crossing a hard boundary called the **Airgap**:

```
┌──────────────────────────┐
│      Human World          │
│ Dashboard · REST API      │
└────────────┬──────────────┘
             │
      Ambassador (auth, routing — never executes)
             │
══════════ AIRGAP ══════════
             │
┌────────────▼──────────────┐
│       AI World             │
│ Planner (LLM) · Coordinator│
└────────────┬──────────────┘
             │
┌────────────▼──────────────┐
│   Execution World           │
│ Policy Engine · Docker Sandbox │
└────────────────────────────┘
```

The **Ambassador** only authenticates and routes — it never executes anything. Everything that runs code goes through the **Execution World**, which is only reachable from the AI World, never directly from the Human World.

### Request lifecycle

```
Client
  │  POST /v1/workspaces/{id}/jobs {command}
  ▼
Ambassador — auth (API key or JWT) → RBAC check → rate limit
  ▼
Policy Engine — validate command against caller's agent-type policy
  ▼ (rejected → 403 + audit log, container never touched)
  ▼ (allowed)
Container Pool — acquire a warm, sandboxed container
  ▼
Docker exec — seccomp, non-root, resource-limited
  ▼
Result — exit code, stdout/stderr, real CPU-seconds (via ContainerStats)
  ▼
Container wiped and returned to pool · Usage recorded · Audit logged
```

### Distributed coordination path

For asynchronous, queued work, tasks flow through a separate Redis-backed coordinator:

```
Task → Redis pending queue (BRPOPLPUSH)
  → Dispatcher pops, validates against per-agent-type policy
  → Executes via the same container pool as the HTTP path
  → On infra failure: PushDelayed into a Redis sorted set (exponential backoff)
  → Promoter loop (1s ticker) moves due retries back to pending
  → After 3 attempts: moved to a dead-letter queue
```

## Tech Stack

| Layer | Technology | Why |
|---|---|---|
| API / Runtime | Go, chi | Concurrency and performance for the request/execution path |
| Sandbox | Docker, seccomp, Linux namespaces | Isolation primitives; ContainerStatsOneShot for real CPU measurement |
| Metadata store | PostgreSQL | Relational integrity for tenants, orgs, usage, audit logs (JSONB for flexible metadata) |
| Queue / Cache | Redis | Atomic primitives (BRPOPLPUSH, sorted sets, INCR) for the reliable queue, delayed retries, and shared rate limiting |
| Task planning | Ollama (local LLM) | Free, local task decomposition via a pluggable LLMProvider interface (OpenAI/Anthropic swap-in ready) |
| Metrics | Prometheus + Grafana | Job outcomes, duration histograms, policy denials, queue depth |
| Tracing | OpenTelemetry + Jaeger | Distributed traces across the ambassador and coordinator |
| Auth | API keys (SHA-256) + JWT (bcrypt passwords) | Dual-auth: machine keys for programmatic access, JWT for human sessions |
| Billing | Stripe (test mode) | Real customer + invoice creation from computed usage |
| Frontend | Next.js 15, TypeScript, Tailwind, Framer Motion, xterm.js | Dashboard for workspace/job management and live terminal streaming |
| Orchestration (partial) | Kubernetes (kind) | Postgres/Redis manifests verified on a local cluster |

## Core Features

**Runtime & Execution**
- Warm, reusable Docker sandbox pool with wipe-before-recycle hygiene
- Seccomp profiles, non-root execution, read-only root filesystem, no network by default
- Real CPU-second measurement via Docker's cgroup stats (not wall-clock time)
- Sync and async job execution, with live WebSocket output streaming

**Policy & Agent Specialization**
- TOML-based policy schema: allow/deny command lists, resource ceilings (CPU, memory, exec time)
- Per-agent-type policy registry — code-agent, data-agent, file-agent, web-agent each get distinct allowed commands and limits, enforced at dispatch time, not just labeled differently
- Hard safety ceilings (8192MB memory, 300s exec time) independent of any user-supplied policy

**Planning & Coordination**
- DAG-based task decomposition with topological sort and cycle detection
- LLM-backed decomposition via Ollama, behind a provider-agnostic interface
- Redis-backed reliable queue, delayed retry with exponential backoff, dead-letter queue after 3 attempts

**Auth, Identity & Multi-tenancy**
- API keys (nx_-prefixed, SHA-256 hashed) and JWT sessions (bcrypt-hashed passwords) — both resolve identically server-side
- RBAC with 3 roles (admin/agent/viewer) and 7 permissions, fail-closed on unknown roles
- Organizations with plan tiers (free/pro/enterprise), linked to API keys for tenant isolation

**Billing** <a name="billing"></a>
- Usage metered from real CPU-seconds, not wall-clock duration
- Live, rolling 30-day invoice computation
- Real Stripe customer and invoice creation (test mode) from computed usage
- See [Monetization Blueprint](#monetization-blueprint) for the business framing of this system

**Observability & Audit**
- Prometheus metrics: job outcomes, duration histograms, policy denials, queue depth
- Grafana dashboards built against real metric data
- OpenTelemetry distributed tracing exported to Jaeger
- Structured JSON audit log covering 6 action types (workspace create/delete, job execute, policy deny, API key create/revoke, organization create)

## Security Model

Security is layered, not a single feature:

```
API Key / JWT → RBAC → Policy Engine → Container Isolation
              → Network Isolation → Filesystem Isolation → Audit Log
```

- **Zero-trust execution** — nothing runs without an explicit policy allow, checked before any container is touched.
- **Fail-closed for security decisions** — an unrecognized role or agent type gets no permissions, never elevated ones.
- **Fail-open for availability** — if Redis (backing the rate limiter) goes down, requests are allowed through rather than taking down the whole API; a documented, deliberate trade-off favoring availability over strict enforcement during infra incidents.
- **Full auditability** — every workspace, job, policy decision, and credential change is logged with actor, resource, and metadata.

## Observability

Every layer is instrumented:

- **Metrics** (GET /metrics, Prometheus format): nexus_job_executions_total, nexus_job_duration_seconds, nexus_policy_denials_total, nexus_queue_depth
- **Tracing**: every HTTP request and every coordinator task carries an OpenTelemetry span, viewable in Jaeger
- **Audit log**: queryable in Postgres (audit_logs table), one row per security-relevant action

## Dashboard

A Next.js dashboard (dark, Linear/Vercel-styled) provides:

- Signup/login (JWT-based sessions)
- Workspace creation and lifecycle (create → run jobs → delete)
- Live job execution with a real-time terminal panel (xterm.js over WebSocket), falling back gracefully to polled results if the job completes before the socket connects
- API key creation/revocation
- Live billing view with one-click Stripe invoice generation

The dashboard is wired to real endpoints only — no mocked data, no fabricated history views for endpoints that don't exist server-side.

## API Reference

All endpoints below are implemented and verified.

```
POST   /v1/auth/signup                          { email, password, organization_id }
POST   /v1/auth/login                           { email, password } -> { token, user }

POST   /v1/organizations                        { name, email } -> org
GET    /v1/organizations/{orgID}
GET    /v1/organizations/{orgID}/invoice
POST   /v1/organizations/{orgID}/invoice/charge

POST   /v1/api-keys                             { role: admin|agent|viewer } -> { plaintext_key }
DELETE /v1/api-keys/{keyID}

POST   /v1/workspaces                           { workspace_id } -> session
GET    /v1/workspaces/{workspaceID}
DELETE /v1/workspaces/{workspaceID}

POST   /v1/workspaces/{workspaceID}/jobs        { command: string[] } -> { job_id, status } (202, async)
GET    /v1/workspaces/{workspaceID}/jobs/{jobID}

GET    /ws/jobs/{jobID}/terminal                (WebSocket — live output while job runs)

GET    /health
GET    /metrics                                 (Prometheus format)
```

Auth: `Authorization: Bearer <token>` — accepts either an API key (nx_...) or a JWT issued by /v1/auth/login.

## Current Scope — what actually works

Every row below has been built and independently verified (curl requests, direct Postgres queries, or dashboard interaction) — not just implemented and assumed working.

| Capability | Status |
|---|---|
| Sandboxed Docker execution (seccomp, non-root, no-network) | Proven |
| Policy engine (allow/deny, resource limits) | Proven — unit tests + live tests |
| Auth: API keys + JWT (dual) | Proven — signup, login, JWT-authenticated request |
| RBAC (admin/agent/viewer) | Proven — unit tests + live permission denial |
| Organizations + multi-tenancy | Proven |
| Workspace/session state machine | Proven — unit tests + deleted-workspace job rejection |
| Sync + async job execution | Proven |
| WebSocket live terminal | Proven (see Known Limitations) |
| LLM task decomposition (Ollama) | Pipeline proven; local model quality is weak (see limitations) |
| Redis-backed coordinator + dispatcher | Proven |
| Delayed retry + dead-letter queue | Proven — full 3-attempt lifecycle observed via a genuine timeout |
| Agent specialization (per-type policy) | Proven — identical command, different agent type, different outcome |
| Prometheus + Grafana | Proven — dashboards built from real job/policy data |
| OpenTelemetry + Jaeger tracing | Proven — spans visible in Jaeger UI |
| Real CPU measurement (not wall-clock) | Proven — CPU-bound vs. idle jobs measurably distinguishable |
| Audit logs (6 action types) | Proven |
| Usage-based billing math | Proven — CPU-seconds times rate, verified against expected cost |
| Stripe integration | Proven — real test-mode customer and invoice created |
| Kubernetes | Partial — Postgres/Redis verified on a kind cluster; Ambassador/Coordinator not deployed (see limitations) |
| Unit tests | 18 tests passing across policy, auth, workspace, planner, billing packages |
| Multi-instance rate limiting | Proven — Redis-backed, shared counter, 429 after limit confirmed |
| Dashboard (Next.js) | Proven — full signup-to-job-execution flow verified live |

## Known Limitations

Documented honestly, not hidden:

- **LLM task decomposition quality**: local Ollama models (3B–7B) reliably collapse multi-step task descriptions into a single node rather than a real dependency graph. The pipeline (parse, validate, topological order) is fully proven independent of model quality; a larger hosted model would be a drop-in improvement via the existing LLMProvider interface.
- **WebSocket terminal timing**: a client must connect while the job is running to see live output. If the job finishes before the socket connects, no historical replay is available — the dashboard falls back to the polled final result in that case.
- **Retry triggers only on infrastructure failures** (container acquire failures, exec/timeout errors), not on application-level non-zero exit codes — this is a deliberate design choice, not a bug: a genuinely broken script will fail identically on every retry.
- **No dedicated container per workspace** — the pool is shared and reused across all workspaces, so "deleting a workspace" cannot "tear down its container" (there isn't one). The real fix implemented instead: job submission against a deleted workspace is rejected outright.
- **usage_records.tenant_id** semantically holds organization_id after a later refactor — functionally correct, but the column name is legacy and not yet renamed.
- **Kubernetes for the Go binaries**: running Ambassador/Coordinator inside kind requires Docker-socket-in-Docker, which is fragile and not representative of a real production setup. The correct fix is a Kubernetes-API-native job runner (spawning real Pods via client-go instead of the Docker SDK) — a separate, larger feature, not implemented here.
- **JWT-authenticated requests** show a synthetic actor ID in audit logs, since no real api_keys row backs a JWT session.
- **Stripe webhook not yet built** — invoices are created in Stripe but payment completion events aren't listened for or reflected back into NEXUS (see Monetization Blueprint).

## Future Scope

- Stripe webhook integration for payment confirmation and automated subscription status updates
- Self-serve plan tier upgrades and a stored, dated invoice history (current invoice endpoint is a live rolling-window computation, not a persisted ledger)
- Real CPU/memory metering feeding directly into Kubernetes-native job scheduling
- Full LLM agent layer — distinct memory and prompts per agent type, not just distinct policies
- Python/Node SDKs (folders scaffolded, not yet implemented)
- Refresh-token flow for longer-lived dashboard sessions

## Local Setup

### Prerequisites

- Go 1.22+
- Node.js 18+
- Docker
- PostgreSQL 16, Redis 7 (via the provided docker-compose.yml)

### Backend

```bash
git clone https://github.com/shreyaabaranwal/Nexus.git
cd Nexus

# Start infra
docker-compose -f deploy/compose/docker-compose.yml up -d

# Run migrations (apply each file in migrations/ in order)
for f in migrations/*.sql; do
  psql "postgres://nexus:nexus@localhost:5432/nexus" -f "$f"
done

# Environment
cp .env.example .env
# fill in STRIPE_SECRET_KEY if you want billing charge tests

# Run
go run ./cmd/ambassador     # API server, :8080
go run ./cmd/coordinator    # background dispatcher (separate terminal)
```

### Frontend

```bash
cd dashboard
npm install
echo "NEXT_PUBLIC_API_BASE_URL=http://localhost:8080" > .env.local
npm run dev                 # http://localhost:3000
```

### Verify

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

Then open http://localhost:3000, sign up against an organization you've created via POST /v1/organizations, and create a workspace.

## Testing

```bash
go test ./... -v
```

18 tests across internal/policy, internal/auth, internal/workspace, internal/planner, and internal/billing — covering policy validation, command allow/deny logic, RBAC permission resolution, API key hashing, session state machine transitions, DAG cycle detection, and billing cost calculation.

## Project Structure

```
nexus/
├── cmd/
│   ├── ambassador/         # API server entrypoint
│   └── coordinator/        # background dispatcher entrypoint
├── internal/
│   ├── api/                 # handlers, middleware, router
│   ├── auth/                 # API keys, JWT, RBAC, password hashing
│   ├── billing/               # usage, rates, invoices, Stripe client
│   ├── agent/                  # per-agent-type policy registry
│   ├── coordinator/              # Redis queue, dispatcher, retry
│   ├── organization/               # multi-tenancy
│   ├── policy/                       # policy schema, validation
│   ├── planner/                        # DAG, LLM-backed decomposition
│   ├── runtime/                          # docker, pool, exec, isolation
│   ├── storage/                            # postgres, redis clients
│   ├── tracing/, metrics/, audit/, websocket/, workspace/, user/
├── dashboard/                # Next.js frontend
├── deploy/
│   ├── compose/                # docker-compose (postgres, redis, grafana, prometheus, jaeger)
│   └── k8s/                     # Kubernetes manifests (partial — see limitations)
├── migrations/                # numbered SQL migrations
└── configs/policies/           # example policy TOML files
```

## Contributing

1. Fork and branch: git checkout -b feat/your-feature
2. Follow existing package boundaries — runtime/execution code belongs in internal/runtime, not scattered into handlers
3. Add tests for new logic-bearing code (see internal/policy, internal/planner for examples)
4. Run go build ./... and go vet ./... before opening a PR
5. Be specific in commit messages and PR descriptions — state what changed and why

---

<div align="center">

**NEXUS** — a runtime built and verified one proven claim at a time.

</div>

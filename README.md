
<div align="center">

```
███╗   ██╗███████╗██╗  ██╗██╗   ██╗███████╗
████╗  ██║██╔════╝╚██╗██╔╝██║   ██║██╔════╝
██╔██╗ ██║█████╗   ╚███╔╝ ██║   ██║███████╗
██║╚██╗██║██╔══╝   ██╔██╗ ██║   ██║╚════██║
██║ ╚████║███████╗██╔╝ ██╗╚██████╔╝███████║
╚═╝  ╚═══╝╚══════╝╚═╝  ╚═╝ ╚═════╝ ╚══════╝
```

**Secure AI Agent Execution Runtime**

*Send your intent. Get back results. Never risk your infrastructure.*

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://golang.org)
[![Python](https://img.shields.io/badge/Python-3.11+-3776AB?logo=python)](https://python.org)
[![Docker](https://img.shields.io/badge/Docker-required-2496ED?logo=docker)](https://docker.com)
[![Redis](https://img.shields.io/badge/Redis-7.0+-DC382D?logo=redis)](https://redis.io)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-336791?logo=postgresql)](https://postgresql.org)
[![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-enabled-F5A800?logo=opentelemetry)](https://opentelemetry.io)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

[**Quick Start**](#-local-setup) · [**Architecture**](#-architecture) · [**API Docs**](#-usage--api-reference) · [**Contributing**](#-contributing)

---

</div>

## 🧭 Table of Contents

- [What is NEXUS?](#-what-is-nexus)
- [The Problem](#-the-problem)
- [The Solution](#-the-solution)
- [Core Concepts](#-core-concepts)
- [Architecture](#-architecture)
- [Workflow Diagram](#-workflow-diagram)
- [Tech Stack](#-tech-stack)
- [Core Features](#-core-features)
- [Observability & Security](#-observability--security)
- [Current Scope](#-current-scope)
- [Future Scope](#-future-scope)
- [Use Cases](#-use-cases)
- [Local Setup](#-local-setup)
- [Usage & API Reference](#-usage--api-reference)
- [Contributing](#-contributing)

---

##  What is NEXUS?

**NEXUS** is a **secure, multi-tenant AI agent execution platform** with a sandboxed runtime and distributed orchestration layer. It is the missing infrastructure layer between your application and the dangerous world of AI-generated code execution.

> *"You send a task to NEXUS. We decompose it, route it to specialized AI agents, execute everything inside isolated sandboxes with zero access to your infrastructure, and hand you back the result — like hiring a secure, autonomous engineering team that can never touch your production systems."*

NEXUS is **not** a chatbot wrapper. It is not a simple code runner. It is:

- A **stateful execution layer** for AI agents with persistent workspaces
- A **policy-driven security engine** that enforces runtime constraints at the infrastructure level — not via prompts
- An **orchestration platform** that decomposes complex tasks into sub-tasks routed to specialized agents
- A **production-grade SaaS foundation** with usage metering, multi-tenancy, and enterprise observability

---

##  The Problem

The modern AI stack has a **fundamental, unsolved security problem** that the entire industry is getting wrong.

### AI agents are being plugged directly into production infrastructure

```
Current Approach (DANGEROUS)
─────────────────────────────────────────────
  User → LLM Agent → Your Database
                    → Your Filesystem  
                    → Your APIs
                    → Your Network
─────────────────────────────────────────────
  One jailbreak. One hallucination.
  One prompt injection. Game over.
```

This creates catastrophic risks:

| Risk | Real-World Impact |
|------|-----------------|
|  **Uncontrolled code execution** | AI runs `rm -rf /`, `pip install malware`, exfiltrates secrets |
|  **No resource limits** | A single runaway agent consumes all CPU/memory, taking down your service |
|  **No audit trail** | You cannot know what an AI agent actually did in your system |
|  **Prompt injection** | Malicious user input redirects agents to attack your own infra |
|  **No isolation** | One compromised agent leaks data to all others |
|  **Ephemeral context** | Agents lose state between calls; cannot complete multi-step tasks |

**The industry is solving the wrong problem.** Adding guardrails on top of an unsafe architecture is a band-aid on a bullet wound.

---

##  The Solution

NEXUS **flips the paradigm entirely.**

```
 NEXUS Approach (SAFE)
─────────────────────────────────────────────────────
  User → Ambassador API
            ↓
       [ARCHITECTURAL AIRGAP — Physics, not Promises]
            ↓
       Task Planner → Agent Coordinator
                           ↓
                    Isolated Sandbox (Docker)
                    ├── No host access
                    ├── No internet (by default)
                    ├── CPU/Memory/Time limits
                    ├── Scoped filesystem only
                    └── Policy enforcement
            ↓
       Result returned safely to User
─────────────────────────────────────────────────────
  Agents cannot reach your infra.
  Not because we asked them nicely.
  Because it is architecturally impossible.
```

The security in NEXUS is **guaranteed by infrastructure**, not by prompt engineering. Agents are physically and architecturally separated from your systems. They operate in a sovereign, isolated environment — a self-contained world that can only communicate with the outside through controlled, audited interfaces.

---

##  Core Concepts

### Session
A persistent, isolated container environment with its own dedicated filesystem. Sessions are long-lived workspaces — not ephemeral one-shot functions.

```
Session Lifecycle:  CREATED → RUNNING → STOPPED → DELETED
                       ↑                   ↓
                       └───── RESUMED ─────┘
```

### Agent
A specialized AI worker assigned to a specific domain of tasks. Agents are stateful within a session — they maintain context, memory, and progress across multi-step workflows. Agent types include:

- `code-agent` — code generation, execution, debugging
- `data-agent` — log parsing, data transformation, analysis
- `file-agent` — file operations, format conversion
- `web-agent` — controlled web access (explicit allowlist only)

### Job (Execution)
A discrete unit of work run inside a sandbox via `docker exec`. Jobs are:
- **Concurrent** — multiple jobs run in parallel
- **Async** — non-blocking, with streaming output
- **Policy-governed** — every job is evaluated against the workspace policy before execution

### Ambassador (API Gateway)
The single entry point for all human interaction with NEXUS. Accepts natural language or structured task payloads, authenticates the caller, and hands off to the Task Planner. The Ambassador is the **only** interface across the airgap.

### Task Planner
An LLM-backed orchestrator that decomposes complex user tasks into a directed graph of sub-tasks. Routes each sub-task to the appropriate agent type based on capability matching.

### Airgap
The architectural boundary that makes NEXUS safe. Agent containers are placed in an isolated network namespace with:
- No outbound internet access by default
- No access to host filesystem
- No access to other tenants' workspaces
- Explicit allowlists for any external access (enforced at `iptables` / Tailscale mesh level)

### Policy Engine
A TOML-based declarative configuration that governs what agents are allowed to do within a workspace:

```toml
[policy]
allow_commands = ["python", "node", "bash", "pip"]
deny_commands  = ["curl", "wget", "nc", "ssh"]
max_cpu_cores  = 2
max_memory_mb  = 512
max_exec_time_s = 30
network_access  = false
filesystem_root = "/workspace"
```

---

##  Architecture

NEXUS is organized into six distinct architectural layers, each with a clear responsibility boundary.

```
┌─────────────────────────────────────────────────────────────────────┐
│                     LAYER 0 — HUMAN INTERFACE                       │
│         Ambassador REST/gRPC API · Python & Node SDKs               │
│                    Dashboard UI (Next.js)                           │
└────────────────────────────┬────────────────────────────────────────┘
                             │  ▲
                  ╔══════════╪══╪══════════╗
                  ║    ARCHITECTURAL        ║
                  ║       AIRGAP            ║
                  ╚══════════╪══╪══════════╝
                             │  │
┌────────────────────────────▼──┴────────────────────────────────────┐
│                    LAYER 1 — TASK PLANNER                           │
│        LLM-backed Decomposer · Sub-task Router · Agent Selector     │
└────────────────────────────┬───────────────────────────────────────┘
                             │
┌────────────────────────────▼───────────────────────────────────────┐
│                  LAYER 2 — AGENT COORDINATOR                        │
│          Redis Task Queue · Agent Pool Manager · Result Aggregator  │
└────────┬───────────┬───────────┬──────────────┬─────────────────┬─-┘
         │           │           │              │                 │
┌────────▼─┐  ┌──────▼─┐  ┌─────▼──┐  ┌────────▼──┐  ┌──────────▼─┐
│  code    │  │  data  │  │  file  │  │   web     │  │  custom    │
│  agent   │  │  agent │  │  agent │  │   agent   │  │  agent     │
└────────┬─┘  └──────┬─┘  └─────┬──┘  └────────┬──┘  └──────────┬─┘
         └───────────┴──────┬────┴──────────────┘                │
                            │                                     │
┌───────────────────────────▼─────────────────────────────────────────┐
│                  LAYER 3 — EXECUTION RUNTIME                         │
│    Docker Workspace Manager · Job Runner · WebSocket Terminal        │
│                      Policy Engine                                   │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │  Container A    Container B    Container C    Container N    │   │
│  │  [Tenant 1]     [Tenant 1]     [Tenant 2]     [Tenant N]    │   │
│  │  CPU: limited   CPU: limited   CPU: limited   CPU: limited  │   │
│  │  NET: isolated  NET: isolated  NET: isolated  NET: isolated │   │
│  └──────────────────────────────────────────────────────────────┘   │
└────────────────────────────┬────────────────────────────────────────┘
                             │
┌────────────────────────────▼───────────────────────────────────────┐
│                   LAYER 4 — STORAGE & STATE                         │
│   Bind-mounted Filesystem · PostgreSQL Metadata · Redis Cache       │
└────────────────────────────┬───────────────────────────────────────┘
                             │
┌────────────────────────────▼───────────────────────────────────────┐
│                    LAYER 5 — OBSERVABILITY                           │
│     OpenTelemetry Traces · Prometheus Metrics · Audit Log Pipeline  │
│                    Grafana Dashboards                                │
└────────────────────────────────────────────────────────────────────┘
```

---

##  Workflow Diagram

```
User
 │
 │  POST /v1/tasks  {"task": "analyze these logs and fix the bug"}
 ▼
Ambassador API (Go)
 │  ├─ Authenticate (API key → tenant lookup)
 │  ├─ Rate limit check
 │  └─ Emit OpenTelemetry trace span
 │
 ▼
Task Planner (Python / LangGraph)
 │  ├─ LLM decomposes task into sub-task graph:
 │  │    [1] parse_logs → [2] identify_error → [3] write_fix → [4] run_tests
 │  └─ Assigns agent type to each node
 │
 ▼
Agent Coordinator
 │  ├─ Pushes sub-tasks to Redis queue
 │  ├─ Resolves dependencies (DAG execution order)
 │  └─ Selects or spawns agents from pool
 │
 ├──────────────────────────────────────────────────────┐
 ▼                                                      ▼
data-agent [sub-task 1]                       code-agent [sub-task 3]
 │  ├─ Request workspace from Runtime          │  ├─ Receives parsed error context
 │  ├─ Policy engine validates request         │  ├─ Generates patch in sandbox
 │  └─ Executes inside Docker container        │  └─ Runs tests via docker exec
 │       ├─ CPU: 1 core max                    │
 │       ├─ Memory: 256MB max                  │
 │       ├─ No network                         │
 │       └─ /workspace/logs only               │
 │                                             │
 └──────────────────┬──────────────────────────┘
                    ▼
            Result Aggregator
             │  ├─ Merges outputs from all agents
             │  ├─ Stores execution record in PostgreSQL
             │  ├─ Emits usage metrics (CPU-sec, mem-GB)
             │  └─ Closes OpenTelemetry trace
             │
             ▼
        Ambassador API
             │
             ▼
           User
     {"status": "success", "result": "Bug fixed in line 47. Tests passing. Patch attached."}
```

---

##  Tech Stack

### Runtime Core — Go
The execution engine is written in Go for maximum performance and concurrency.

| Component | Technology | Reason |
|-----------|------------|--------|
| HTTP API | `chi` router | Lightweight, idiomatic Go middleware |
| WebSocket | `gorilla/websocket` | Battle-tested terminal streaming |
| Container management | Docker SDK for Go | First-class API, goroutines per connection |
| Database ORM | `sqlc` + `pgx` | Type-safe SQL, no reflection overhead |
| Config | TOML policy files | Human-readable, auditable policy as code |

### Agent Layer — Python
AI orchestration is Python-first, where the ecosystem lives.

| Component | Technology | Reason |
|-----------|------------|--------|
| Agent framework | `LangGraph` | State machine model for multi-step agents |
| Agent service | `FastAPI` | Async, production-grade, auto OpenAPI |
| LLM integration | `OpenAI` / `Anthropic` SDK | Best-in-class model access |
| Inter-service | gRPC / internal HTTP | Go runtime ↔ Python agent service |

### Infrastructure

| Component | Technology | Purpose |
|-----------|------------|---------|
| Containers | **Docker** (MVP) → **Kubernetes** (scale) | Sandbox isolation |
| Task queue | **Redis** + BullMQ pattern | Agent coordination, pub/sub |
| Primary DB | **PostgreSQL** | Session metadata, tenant data, usage records |
| Cache | **Redis** | Session state, WebSocket fan-out |
| Networking | **Tailscale / iptables** | Airgap enforcement — the NEXUS security moat |
| Secrets | **Vault** (optional) | API key management at scale |

### Observability & Billing

| Component | Technology | Purpose |
|-----------|------------|---------|
| Distributed tracing | **OpenTelemetry** | End-to-end request traces across all layers |
| Metrics | **Prometheus** + **Grafana** | CPU-sec/tenant, queue depth, pool hit rate |
| Billing | **Stripe** Usage API | CPU-second and exec-count metering |
| Logs | Structured JSON | Audit trail with command, output, duration, policy decisions |

### Frontend

| Component | Technology |
|-----------|------------|
| Dashboard | **Next.js** (App Router) |
| Styling | **Tailwind CSS** |
| Real-time terminal | **xterm.js** + WebSocket |

---

##  Core Features

###  Architectural Airgap
Agents live in a sovereign network namespace. They cannot reach your databases, APIs, or filesystem. This is enforced at the kernel networking level — not via system prompts. The boundary is physical.

###  LLM-powered Task Decomposition
Submit a complex goal in natural language. The Task Planner, backed by a frontier LLM and LangGraph state machines, breaks it into a dependency graph of sub-tasks and routes each to the most capable agent.

###  Persistent Workspaces
Sessions are long-lived containers with bind-mounted persistent storage. Files written during task execution survive agent restarts. Agents are stateful co-workers, not stateless functions.

###  Policy Engine (TOML)
Every workspace is governed by a declarative policy file. Allow/deny specific commands. Cap CPU, memory, execution time, and network access. This is your enterprise compliance and security moat.

###  Real-time WebSocket Terminal
Stream agent output live. Attach an interactive terminal to any running session. Watch execution happen in real time — critical for debugging and transparency.

###  Concurrent Execution
Multiple agents and jobs run in parallel across sessions. Goroutine-per-connection model in the runtime. Redis-coordinated task scheduling across the agent pool.

###  Multi-tenancy
Complete tenant isolation via namespaced workspaces. Each organization gets isolated containers, separate filesystem roots, and scoped database records. Enterprise tier gets VPC-level separation.

###  Usage Metering
Every CPU-second and memory-GB is tracked per tenant. Usage events are emitted to Stripe on job completion. Pay-as-you-go billing built in from day one.

###  RBAC
Three built-in roles with fine-grained permission boundaries:

| Role | Capabilities |
|------|-------------|
| `admin` | Full access: create/delete workspaces, manage policies, view all logs |
| `agent` | Execute jobs, read/write workspace filesystem, stream terminal |
| `viewer` | Read-only: view logs, execution history, metrics |

###  Session Recovery
Session metadata is persisted in PostgreSQL. On restart, NEXUS automatically reconciles with Docker — recovering running containers, cleaning up orphans, and restoring workspace state. No lost work.

---

##  Observability & Security

### Observability Stack

```
Request enters NEXUS
       │
       ▼
[OpenTelemetry SDK] — trace span created (Go layer)
       │
       ├──→ Ambassador API span
       ├──→ Task Planner span (Python)
       ├──→ Agent execution span
       └──→ Container exec span
                    │
                    ▼
             [Jaeger / Tempo]  ← distributed traces
             [Prometheus]      ← metrics
             [Grafana]         ← dashboards
             [Audit log sink]  ← immutable event log
```

**Metrics tracked (Prometheus):**

| Metric | Description |
|--------|-------------|
| `nexus_exec_duration_seconds` | Execution time per job, per tenant |
| `nexus_cpu_seconds_total` | CPU consumption per workspace |
| `nexus_container_pool_hit_rate` | Container reuse efficiency |
| `nexus_queue_depth` | Redis task queue backlog |
| `nexus_policy_denials_total` | Policy violation attempts |
| `nexus_active_sessions` | Live container count |

**Audit log format (structured JSON):**
```json
{
  "timestamp": "2026-05-01T14:32:00Z",
  "tenant_id": "org_abc123",
  "session_id": "ses_xyz789",
  "job_id": "job_001",
  "command": "python fix.py",
  "exit_code": 0,
  "duration_ms": 1243,
  "cpu_seconds": 0.89,
  "memory_peak_mb": 187,
  "policy_decision": "ALLOWED",
  "agent_type": "code-agent"
}
```

### Security Architecture

```
Defense-in-depth: 5 layers

Layer 1: API Authentication
  └─ API keys per tenant, hashed in DB, rate-limited per key

Layer 2: Authorization  
  └─ RBAC middleware — every request checks role permissions

Layer 3: Policy Engine
  └─ Command allowlist/denylist evaluated before every exec

Layer 4: Container Isolation
  └─ Each session = separate Docker container
  └─ Linux namespaces: PID, NET, MNT, USER
  └─ seccomp profiles, read-only root filesystem

Layer 5: Network Airgap
  └─ iptables rules: DROP all outbound by default
  └─ Explicit allowlist via Tailscale ACLs
  └─ Zero host network access
```

---

##  Current Scope

NEXUS is currently in **Phase 3 (Active Development)**.

**What works today:**

- ✅ Docker sandbox runtime — container-per-session with full isolation
- ✅ REST API for workspace management (create, start, stop, delete sessions)
- ✅ Job execution via `docker exec` with async result streaming
- ✅ WebSocket interactive terminal
- ✅ Scoped filesystem (upload, download, no path traversal)
- ✅ Session persistence — SQLite → PostgreSQL metadata store
- ✅ RBAC (admin / agent / viewer roles)
- ✅ Structured JSON audit logs
- ✅ Policy engine (TOML) — command allow/deny, resource limits
- ✅ Basic LangGraph agent with task decomposition (2-3 step tasks)
- ✅ Redis task queue connecting Go runtime and Python agent service
- ✅ Airgap — iptables-based network isolation per container
- ✅ OpenTelemetry instrumentation (Go layer)
- ✅ Docker Compose local development environment

---

##  Future Scope

**Phase 4 — Observability (Q3 2026)**
- [ ] Full OpenTelemetry across Go + Python layers
- [ ] Prometheus metrics server + Grafana dashboards
- [ ] Execution replay — replayable audit trails for agent sessions
- [ ] Anomaly detection on policy violation patterns

**Phase 5 — SaaS Launch (Q4 2026)**
- [ ] Multi-tenant namespacing with namespace-per-org
- [ ] Stripe usage-based billing (CPU-second + exec-count metering)
- [ ] Next.js dashboard — workspace management, live logs, billing
- [ ] API key management UI
- [ ] Container pooling — pre-warmed containers for cold-start elimination
- [ ] Public beta

**Phase 6 — Enterprise & Scale (2027)**
- [ ] Kubernetes-native runtime — namespace-per-tenant, K8s NetworkPolicy
- [ ] VPC-level tenant isolation (enterprise tier)
- [ ] Session snapshots & prebuilds — save and restore workspace state
- [ ] Advanced agent specialization marketplace
- [ ] Distributed agent execution across multi-node clusters
- [ ] Agent tracing — visual graph of agent decision paths
- [ ] Self-healing agent logic — agents diagnose failures and retry with alternate strategies
- [ ] Shared knowledge library — agents contribute learnings to per-tenant knowledge base
- [ ] SOC 2 Type II compliance package

---

##  Use Cases

| Use Case | Description |
|----------|-------------|
|  **AI Copilot Backend** | Safely run code generated by your AI coding assistant — no risk to production |
|  **Secure Code Interpreter** | Build a ChatGPT Code Interpreter clone with enterprise-grade isolation |
|  **Automation Pipelines** | Multi-step data pipelines orchestrated by AI agents, executed safely |
|  **Dev Sandboxes** | Ephemeral or persistent dev environments spun up via API |
|  **Multi-Agent Research** | Coordinate multiple specialized agents on complex research workflows |
|  **CI/CD Auto-Debugging** | Agents that read failed CI logs, write fixes, and run tests — all isolated |
|  **Data Workflow Automation** | ETL, log analysis, report generation — all in sandboxed containers |
|  **Enterprise AI Governance** | Full audit trail and policy enforcement for AI usage compliance |

---

##  Local Setup

### Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.22+ | [go.dev](https://go.dev/dl/) |
| Python | 3.11+ | [python.org](https://python.org) |
| Docker | 24.0+ | [docs.docker.com](https://docs.docker.com/get-docker/) |
| Docker Compose | 2.0+ | Included with Docker Desktop |
| Make | any | system package manager |

### Clone & Configure

```bash
git clone https://github.com/yourusername/nexus.git
cd nexus
cp config/config.example.toml config/config.toml
```

Edit `config/config.toml`:

```toml
[server]
port = 8080
host = "0.0.0.0"

[database]
url = "postgres://nexus:nexus@localhost:5432/nexus"

[redis]
url = "redis://localhost:6379"

[docker]
socket = "/var/run/docker.sock"
default_image = "nexus-sandbox:latest"

[auth]
admin_api_key = "your-admin-key-here"

[agent]
openai_api_key = "sk-..."        # or use Anthropic
service_url = "http://localhost:8001"
```

### Build & Start (Full Stack)

```bash
# Build the sandbox base image
make build-sandbox-image

# Start infrastructure (Postgres, Redis)
docker compose up -d postgres redis

# Run database migrations
make migrate

# Start the Go runtime
make run-runtime

# In a new terminal — start the Python agent service
cd agent && pip install -r requirements.txt
uvicorn main:app --port 8001 --reload

# (Optional) Start the Next.js dashboard
cd dashboard && npm install && npm run dev
```

### Verify Installation

```bash
# Health check
curl http://localhost:8080/health

# Create a workspace
curl -X POST http://localhost:8080/v1/workspaces \
  -H "Authorization: Bearer your-admin-key-here" \
  -H "Content-Type: application/json" \
  -d '{"name": "test-workspace", "image": "nexus-sandbox:latest"}'
```

### Docker Compose (Full Stack, One Command)

```bash
# Start everything
docker compose --profile full up -d

# View logs
docker compose logs -f nexus-runtime

# Stop everything
docker compose down
```

### Architecture (Local Setup)

```
localhost:3000  →  Next.js Dashboard
localhost:8080  →  NEXUS Runtime API (Go)
localhost:8001  →  Agent Service (Python/FastAPI)
localhost:5432  →  PostgreSQL
localhost:6379  →  Redis
localhost:16686 →  Jaeger UI (traces)
localhost:9090  →  Prometheus
localhost:3001  →  Grafana
```

---

##  Usage & API Reference

### Create a Workspace

```bash
POST /v1/workspaces
Authorization: Bearer <api-key>

{
  "name": "my-workspace",
  "image": "nexus-sandbox:python311",
  "policy": {
    "allow_commands": ["python", "pip", "bash"],
    "deny_commands": ["curl", "wget"],
    "max_cpu_cores": 2,
    "max_memory_mb": 512,
    "max_exec_time_s": 60,
    "network_access": false
  }
}

# Response
{
  "workspace_id": "ws_abc123",
  "status": "running",
  "created_at": "2026-05-01T12:00:00Z"
}
```

### Execute a Job

```bash
POST /v1/workspaces/{workspace_id}/jobs
Authorization: Bearer <api-key>

{
  "command": "python analyze.py",
  "async": true
}

# Response (streaming via WebSocket or polling)
{
  "job_id": "job_xyz789",
  "status": "running",
  "stream_url": "ws://localhost:8080/v1/jobs/job_xyz789/stream"
}
```

### Submit a Task (AI Agent)

```bash
POST /v1/tasks
Authorization: Bearer <api-key>

{
  "task": "Read the logs in /workspace/app.log, find the error, write a Python fix, and run tests.",
  "workspace_id": "ws_abc123",
  "agent_config": {
    "max_steps": 10,
    "agent_types": ["data-agent", "code-agent"]
  }
}

# Response
{
  "task_id": "task_001",
  "status": "queued",
  "result_url": "/v1/tasks/task_001/result"
}
```

### File Operations

```bash
# Upload a file to workspace
POST /v1/workspaces/{workspace_id}/files
Content-Type: multipart/form-data
file=@./myfile.py&path=/workspace/myfile.py

# Download a file
GET /v1/workspaces/{workspace_id}/files?path=/workspace/output.csv

# List files
GET /v1/workspaces/{workspace_id}/files?dir=/workspace
```

### WebSocket Terminal

```javascript
// Connect to interactive terminal
const ws = new WebSocket('ws://localhost:8080/v1/workspaces/{workspace_id}/terminal');

ws.onmessage = (event) => {
  term.write(event.data);  // xterm.js output
};

ws.send(JSON.stringify({ input: 'python --version\n' }));
```

### Python SDK (Quick Example)

```python
from nexus_sdk import NexusClient

client = NexusClient(api_key="your-api-key", base_url="http://localhost:8080")

# Create workspace
ws = client.workspaces.create(
    name="my-workspace",
    image="nexus-sandbox:python311"
)

# Submit a multi-step task
task = client.tasks.create(
    workspace_id=ws.id,
    task="Analyze the data.csv file, compute summary statistics, and generate a report."
)

# Poll for result
result = client.tasks.wait(task.id)
print(result.output)
```

---

##  Contributing

Contributions are welcome. NEXUS is built on the belief that safe AI execution infrastructure should be open and community-driven.

### Development Setup

```bash
# Fork and clone
git clone https://github.com/yourusername/nexus.git
cd nexus

# Install development tools
make install-dev-tools

# Run tests
make test                   # unit tests
make test-integration       # integration tests (requires Docker)
make lint                   # golangci-lint + ruff

# Format code
make fmt
```

### Contribution Areas

| Area | Skills Needed | Good First Issue? |
|------|--------------|------------------|
| Go runtime | Go, Docker SDK |  Yes |
| Python agent layer | Python, LangGraph |  Yes |
| Policy engine | Go, TOML |  Yes |
| Observability | OpenTelemetry, Prometheus |  Medium |
| Kubernetes runtime | K8s, Helm |  Advanced |
| Dashboard UI | Next.js, TypeScript |  Yes |
| Documentation | Writing |  Yes |

### Pull Request Guidelines

1. **Fork** the repository and create a feature branch: `git checkout -b feat/your-feature`
2. **Write tests** for new functionality — aim for >80% coverage on new code
3. **Follow code style** — Go: `gofmt`, Python: `ruff`
4. **Update documentation** — README, inline comments, and OpenAPI spec if API changes
5. **Open a PR** with a clear description of what changed and why
6. **Link an issue** if one exists

### Commit Convention

```
feat: add container pooling for cold-start reduction
fix: resolve session recovery race condition on restart  
docs: update architecture diagram with agent coordinator
perf: reduce Redis round-trips in task queue consumer
security: enforce iptables rules before container start
```

### Reporting Issues

Please use GitHub Issues with the appropriate label:

- `bug` — something broken
- `feature` — new capability request
- `security` — **email maintainers directly** for security issues: security@nexus.dev

---

<div align="center">

---

**NEXUS** — *The runtime layer for the age of AI agents.*

Built with security as infrastructure, not an afterthought.

[⭐ Star this repo](https://github.com/yourusername/nexus) · [🐛 Report a Bug](https://github.com/yourusername/nexus/issues) · [💬 Discussions](https://github.com/yourusername/nexus/discussions)

</div>

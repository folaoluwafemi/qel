# Qel v1 — Converged Architecture & Blueprint

> **Personal Cognitive OS & Universal Reference Brain** — *Vault + Bank + Dreamer + Calm Shell*

---

## 1. Core Decisions (Locked)

| Layer | Decision | Why |
|---|---|---|
| **Backend & Workers** | **Go (`apps/server`)** — feature-first, pragmatic DDD | Tiny RAM footprint on Oracle OCI ARM, single static binary, native goroutine workers, zero Cloudflare Worker runtime limits. |
| **Memory Bank** | **Self-hosted Hindsight** (`ghcr.io/vectorize-io/hindsight`, MIT) | Battle-tested `retain` / `recall` / `reflect`, 4-strategy hybrid retrieval (semantic + BM25 + graph + temporal), native MCP endpoint shared across Qel & external agents. |
| **The Vault (Immutable Raw Store)** | **Cloudflare R2** now (10 GB free, \$0 egress) behind standard **S3** env vars + thin Postgres `vault_objects` | Immutable ground truth for raw audio, PDFs, images, links, notes, and exports. Swap to **Oracle OCI Object Storage** later by changing 3 env vars. |
| **Dynamic Dreaming** | **Grouped async consolidation worker** (`internal/dream`) | Inspired by Supermemory's *Dynamic Dreaming*: never freeze noisy single-turn snapshots. Batch processed Vault items asynchronously, retain durable contextualized facts into Hindsight, and synthesize Briefs. |
| **Ingestion & Backfill** | **Headless Go workers** (`internal/ingest`) | Groq Whisper for voice memos, web/YouTube metadata & transcript extraction, PDF/image text extraction, plus idempotent **YouTube Takeout JSON** and **Instagram Saved Export JSON** importers. |
| **Audio / TTS** | **No TTS in v1** | Serendpt screenshots guide the calm editorial form factor and clean reading/playback layout for real voice memos & briefs—not synthetic TTS conversion. |
| **Infinite Canvas** | **Parked as an optional v2 modality** | A spatial board modality you can open when desired, not the default home screen. |
| **Future Agency / Computer Use** | **Use external tools via MCP** | Expose Qel's Memory Bank over Hindsight MCP + clean REST endpoints so coding agents and future computer-use tools plug straight into one shared brain. |
| **Brand & Form Factor** | **Serendpt calm layout × Qel Brand** | Warm cream paper canvas (`#F7F5F0`), warm charcoal ink (`#171614`), **Arizona Flare** display headers, **Geist / Inter** UI, **Geist Mono** telemetry, and **Qel Fiery Orange (`#FF4D00`)** + Soft Coral (`#FF8360`). |

---

## 2. System Topology (Local Dev & Oracle OCI)

```text
[Web Shell / Mobile / Chrome Extension / CLI]
                     │  HTTPS (Bearer API Token)
                     ▼
          ┌──────────────────────┐
          │   qel-server (Go)    │  :8080
          │  ├─ internal/vault   │───► S3 Object Storage (Cloudflare R2 → Oracle OCI)
          │  ├─ internal/ingest  │───► Headless AI (Groq Whisper, Gemini/OpenAI Flash)
          │  ├─ internal/dream   │───► Grouped Async Dreaming + Briefs
          │  ├─ internal/chat    │───► Grounded Chat (Hindsight recall + Vault citations)
          │  └─ internal/memory  │───┐
          └──────────┬───────────┘   │ HTTP (internal Docker network)
                     │               ▼
                     │     ┌───────────────────────┐
                     │     │  Hindsight (Docker)   │  :8888 (private/Tailscale only!)
                     │     │  ├─ /v1/default/banks │  :9999 (dashboard, private only)
                     │     │  └─ /mcp/{bank_id}/   │◄── Claude Code / future MCP tools
                     │     └───────────┬───────────┘
                     ▼                 ▼
          ┌────────────────────────────────────────┐
          │   PostgreSQL + pgvector (Docker)       │
          │   ├─ DB: qel       (Vault/Chat/Briefs) │
          │   └─ DB: hindsight (Memory Bank)       │
          └────────────────────────────────────────┘
```

---

## 3. Non-Negotiable Operational Rules

1. **The Vault holds raw truth; the Bank holds durable facts.** Never push raw multi-hour transcripts or binary blobs directly into Hindsight. Summarize/distill in `internal/dream` and cite the `vault_object_id`.
2. **Three real timestamps on Vault data:** `ingested_at` (when Qel received it), `recorded_at` (when the artifact/memo was created), and `occurred_at` (when the underlying life event happened).
3. **Never file facts under `"general"`.** Every `retain` item carries a real, specific context string (`source:<modality> | <title/topic> | <date>`).
4. **Fast `recall` by default; `reflect` sparingly.** Interactive chat uses `recall` for low latency and low cost. `reflect` is reserved for Dreaming Briefs or explicit deep-synthesis queries.
5. **Never expose Hindsight ports (8888/9999) to the public internet.** On Oracle OCI, bind Hindsight to `127.0.0.1` or reach it strictly over Tailscale/SSH tunnel; only expose `qel-server` behind TLS + auth.

---

## 4. Go Backend Feature Layout (`apps/server`)

```text
apps/server/
├── cmd/qeld/main.go             # Composition root: config, DB, S3, Hindsight, workers, HTTP router
└── internal/
    ├── platform/                # Thin shared infra (config, db/migrations, storage/s3, llm, httpx)
    ├── memory/                  # Hindsight Memory Bank port & HTTP adapter
    ├── vault/                   # Immutable Vault objects, SHA-256 dedup, S3 uploads
    ├── ingest/                  # Multi-modal extractors (audio, web/YT) + Takeout/IG importers + worker
    ├── dream/                   # Grouped Dynamic Dreaming consolidation + Brief generation + scheduler
    └── chat/                    # Memory-grounded conversational sparring partner
```

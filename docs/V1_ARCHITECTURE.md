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
| **Ingestion & Backfill** | **Headless Go workers** (`internal/ingest`) | Groq Whisper for voice memos (oversized audio is re-encoded to fit), web page text, YouTube title/channel metadata (**no transcripts in v1**: YouTube blocks datacenter IPs), PDF text via `pdftotext`, vision descriptions for images, plus idempotent **YouTube Takeout JSON** and **Instagram Saved Export JSON** importers. |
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
          │  ├─ internal/ingest  │───► Headless AI (Groq: voice + images → text)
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
6. **Vault media is private.** Files are only reachable through short-lived signed URLs. Never attach a public domain to the vault bucket.
7. **A provider failure never consumes a capture.** If the model is down, retired or out of quota, objects stay queued. Raw text is never dumped into the Bank as a fallback.
8. **"Configured" is not "working".** `/health` exercises storage, Hindsight, and the Gemini and Groq model names, and reports `degraded` if any fails.
9. **Single owner in v1.** One API key, one user, one bank. Identity is never taken from a request header.
10. **Pin image versions.** Hindsight owns its own schema, so upgrades are deliberate.
11. **Qel learns from the user's words, never its own.** Every fact taken from a chat must quote the user's message, and the server drops any that doesn't.
12. **Never sound surer than the evidence.** Every fact carries how it is known, and unknown labels count as guesses.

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

---

## 5. Models: Groq Reads, Gemini Thinks

**Artifacts** are the things you keep: voice memos, images, PDFs, links, notes (`vault_objects` in the database). Groq's only job is turning them into text. Everything that reasons over that text runs on Gemini.

| Role | Provider | Env var | Model |
|---|---|---|---|
| Voice to text | Groq | `WHISPER_MODEL` | `whisper-large-v3-turbo` |
| Image to text | Groq | `GROQ_VISION_MODEL` | `qwen/qwen3.8-27b` |
| Chat | Gemini | `LLM_CHAT_MODEL` | `gemini-3.1-flash-lite` |
| Dreaming and fallback briefs | Gemini | `LLM_DREAM_MODEL` | `gemini-3.1-flash-lite` |
| Hindsight consolidation and reflect | Gemini | `HINDSIGHT_API_LLM_MODEL` | `gemini-3.1-flash-lite` |

**Fallback.** Gemini's free models are often overloaded, so each call gets 25 seconds before moving to the next model in `LLM_FALLBACK_MODELS`. Each model has its own quota, so this also stretches the free tier. Only the Flash-Lite models are used, to stay cheap once the key is paid.

PDFs and web pages are read by local tools and cost nothing. **Development runs on the free Gemini tier, with zero spend.** Google uses free-tier content to improve its products, so **switch to a paid key before anyone else's data goes in**. That is a key change only, no code. Prompt budgets still fit an 8k tokens/minute tier.

- **One LLM pass per capture.** The dreamer distils facts and names their entities; Hindsight stores them as given (`RETAIN_EXTRACTION_MODE=chunks`). Its default mode would spend another ~4k tokens on every capture.
- **Captures dream first.** Things you deliberately kept always go before bulk imports.
- **Imports dream as patterns.** 150 history items become one compact prompt looking for recurring taste, so a 10,000-video Takeout costs about 70 requests rather than thousands.
- **Briefs** are written at most once a day, when at least 3 new captures have been dreamed, or on demand.

### Learning from chats

Chats are remembered automatically; there is no save button.

- Once a chat has been quiet for 20 minutes (`CHAT_QUIET_PERIOD`), the dreamer reads what is new since last time, in about one model request. If the chat resumes, only the new part is read next.
- The cursor is an insert-ordered sequence (`messages.seq`), so a message that arrives mid-pass is never skipped.
- Each pass writes its own Hindsight document, `chat:<conversation>:<cursor>`, because reusing a document id replaces what was there.
- **"Don't remember this"** in a chat stops learning from it and forgets what it already taught. Turning it back on relearns the whole chat.

### How sure Qel is

| Label | Meaning | How chat words it |
|---|---|---|
| `stated` | The user said it plainly | "You decided..." |
| `tentative` | They were leaning or considering | "You were leaning towards..." |
| `sourced` | Something they saved says it | "The lease you saved says..." |
| `inferred` | Worked out from behaviour | "I get the sense that..." |

- The server caps the label by its source: bulk imports are always `inferred`, and a saved item with no words from the user can't be `stated`.
- The label is stored as the **only** Hindsight tag. Tags survive when facts are merged and metadata does not. Hindsight merges only facts with identical tags, so guesses add up with guesses and never blend into what the user said.
- `proof_count` is how many facts a merged memory rests on. It makes a guess stronger, not a statement. It depends on Hindsight's background merge, which can lag on a free model tier.
- When memories disagree, chat shows both with dates and asks. Hindsight's `scores` are search relevance, not certainty, and are not used here.

## 6. Failure and Recovery

- Extraction retries after 1, 4 and 16 minutes, then marks the object `failed`; the original is always kept and can be retried from the reader.
- Objects interrupted by a restart are requeued on startup.
- A capture the dreamer cannot process is isolated by halving the batch, then skipped, so it cannot block the queue.
- Both databases are dumped nightly into the bucket under `backups/` (7 rolling daily, plus monthly). Restore steps are in `deploy/oci/README.md`.

## 7. Client Surfaces

- **Web shell** (`/app`): home, capture (text, link, file, voice), chat with citations and certainty labels, library search, reader, briefs, imports. Unlocks with the API key, stored only on that device.
- **Browser extension:** page, link, selection and image capture. The canvas new tab is disabled while the board is parked.

## 8. Not in v1

YouTube transcripts, OCR for scanned PDFs, multiple users, native mobile, TTS, the Infinite Board, and a public MCP endpoint (reach Hindsight's MCP over an SSH tunnel).

`docs/MVP.md`, `docs/ARCHITECTURE.md` and `apps/api` describe the earlier Supabase/Workers direction and are superseded by this document.

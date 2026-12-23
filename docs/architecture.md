# Architecture

This document describes how the RWCG backend is put together: what runs, how
data flows, and where each concern lives in the repository.

## System overview

The backend indexes three families of smart contracts on Arbitrum —
**CosmicGame** (a round-based bidding game with V1–V4 mechanics, prizes,
raffles, staking, charity, Cosmic Signature marketplace views and the V4
art-auction module — see [art-auction.md](art-auction.md)), **RandomWalk**
(an NFT collection with a multi-collection marketplace and community
ranking) and **ChaosZero** (a CST-denominated prediction market — see
[chaoszero.md](chaoszero.md)) — into PostgreSQL, and serves that data
through a JSON API.

```mermaid
flowchart LR
    subgraph chain [Arbitrum]
        rpc[JSON-RPC node]
    end
    subgraph indexers [Indexers]
        cgetl[cg-etl]
        rwetl[rw-etl]
        czetl[cz-etl]
    end
    subgraph storage [PostgreSQL]
        db[(layer1 + cg_* + rw_* + cz_* tables)]
    end
    subgraph serving [Serving]
        api[apiserver]
    end
    subgraph consumers [Consumers]
        fe[Frontends]
        apx[apiexplorer]
        bots[notibot / alarms]
        faq[faq-bot Python RAG]
    end
    rpc --> cgetl --> db
    rpc --> rwetl --> db
    rpc --> czetl --> db
    db --> api --> fe
    api --> apx
    db --> bots
    api -- proxy --> faq
```

## Data flow

1. **Ingest.** `cg-etl`, `rw-etl` and `cz-etl` are thin configurations of
   the shared indexing engine (`internal/indexer`), which polls the chain
   head and fetches contract logs in adaptive batches via `eth_getLogs`.
   Each log's block and transaction are persisted (`block`, `transaction`,
   `evt_log` with the raw RLP), chain reorganizations are detected via
   block-hash checks and rolled back, then the event is dispatched through
   the typed handler registry (`internal/indexer/cosmicgame`,
   `.../randomwalk`, `.../chaoszero`): a pure decode step turns the log into
   a domain event, a store step writes it to its domain table (`cg_bid`,
   `cg_prize_claim`, `rw_mint_evt`, `cz_trade`, ...).
   CosmicGame keeps both V2 and V3 event topics registered; V3 adds multi-NFT
   claims, normalized bid-reward shares and bounded recovery of the
   event-less `championDurations(round)` snapshot. V3.1 additionally indexes
   every historic `PrizesWallet` contract, reads the consolidated
   `roundStats()` getter in place of the removed per-round getters, and
   decodes the DAO governance admin events. V4 adds the art-auction module:
   the game proxy announces each (non-upgradeable) auction contract via
   `ArtAuctionConfigured`, and the ETL grows its watched-address set from
   those announcements at runtime, with announcement-window backfill and a
   startup recovery pass — see [art-auction.md](art-auction.md). ChaosZero's
   contracts are immutable singletons, so `cz-etl` is the simplest wiring of
   the same engine — fixed address set, no contract-parameter drift audit
   (see [chaoszero.md](chaoszero.md)). Evented configuration is audited
   read-only against chain state, while event-less observations live
   in `cg_live_state_updates` rather than synthetic event rows. All of
   a block's writes — rows, domain writes and the processing watermark —
   commit in one database transaction
   ([ADR-0010](adr/0010-transactional-ingestion.md)), so readers never see a
   partially applied block and the watermark can never disagree with the
   data it acknowledges. Failed blocks roll back cleanly and batches retry
   with exponential backoff (the process exits only after repeated
   consecutive failures). PostgreSQL triggers maintain aggregate tables
   (`cg_bidder`, `cg_glob_stats`, ...) so reads stay cheap.
2. **Serve.** `apiserver` exposes the domain tables through two API
   generations: the OpenAPI-first v2 API ([openapi-v2.yaml](openapi-v2.yaml))
   is the canonical surface — its endpoint inventory is complete and every v1
   read/write behavior has a bounded replacement (mapped in
   [api-v2-migration.md](api-v2-migration.md)) — while the frozen v1 API
   ([openapi.yaml](openapi.yaml)) is deprecated: every v1 response carries an
   RFC 9745 `Deprecation` header and a migration-guide `Link` (plus an RFC
   8594 `Sunset` header once `V1_SUNSET_AT` announces the removal date), and
   v1 keeps answering byte-identically until the ADR-0005 sunset gates are
   met. V2 handlers implement generated strict stdlib interfaces on an
   injected `internal/api/v2.Server`; both versions share the same middleware
   and pgx store. The server also exposes ERC-721 `tokenURI` metadata at
   `/metadata/:token_id` (host-dispatched between the two collections, and
   permanently outside the versioned API because the deployed contracts pin
   the path) and the NFT image/video asset mirror at `/images/*`. The v2
   surface includes the paginated round chat API
   (`internal/api/v2/chat.go`, see [chat-api.md](chat-api.md)), and the
   server runs the background NFT-traits ingestion loop (`internal/nftraits`,
   configured via the `NFT_TRAITS_*` variables) that feeds the served
   ERC-721 metadata.
3. **Notify.** `notibot` polls for new events and posts to Discord/Twitter;
   `rwalk-alarm` and `srvmonitor` watch service health and alert via WhatsApp
   and a terminal dashboard.

## Repository layout

| Path | Contents |
|------|----------|
| `cmd/apiserver` | JSON API server (net/http ServeMux via `internal/api/httpx`): routing, TLS, static assets, health, metrics |
| `cmd/apiexplorer` | Developer dashboard web UI over the JSON API (listens on `APIEXPLORER_PORT`, default 9091; upstream `API_BASE`, default `http://127.0.0.1:9090`) |
| `cmd/cg-etl`, `cmd/rw-etl`, `cmd/cz-etl` | Chain indexers, one per contract family |
| `cmd/czmigratecheck` | Applies every goose migration to a scratch database (`CZCHECK_DSN`) to validate new migrations; `CZCHECK_INSERTS=1` also exercises the ChaosZero insert shapes |
| `cmd/notibot` | Discord/Twitter mint & trade notifications (thin wiring of `internal/notify/rwbot`, shared with `rwctl notify-bot`) |
| `cmd/freezer-scan`, `cmd/freezer-verify` | Geth freezer-file reader for historical backfill (scan pipeline in `internal/freezer/scan`, DB comparison in `internal/freezer/verify`) |
| `cmd/imggen-monitor` | Verifies/regenerates NFT image+video artifacts (engine in `internal/ops/imggen`) |
| `cmd/srvmonitor`, `cmd/loganomaly`, `cmd/rwalk-alarm` | Ops monitoring daemons (engines in `internal/srvmonitor` and `internal/notify/urlalarm`) |
| `cmd/cgctl`, `cmd/rwctl`, `cmd/opsctl` | Thin operator CLI wiring (contract interaction, social tools, data ops) |
| `cmd/covergate` | Coverage-policy gate (ADR-0006) for Go coverage profiles (engine in `internal/covergate`) |
| `internal/api` | HTTP stack: frozen v1 handlers, generated/injected `v2`, the `chaoszero` module, `httpx` router, `faq` proxy, shared middleware |
| `internal/store` | pgx-native database layer: pool-owning `Store`, `cosmicgame`/`randomwalk`/`chaoszero` repos and collection-scoped shared `marketplace` reads (ADR-0002) |
| `internal/indexer` | Shared indexing engine: polling loop, batch/retry policy, block ops, chain-split handling, backfill, ETL metrics; typed event-handler registry plus reusable adaptive `logscan` ranges |
| `internal/ops` | Context-aware engines behind `opsctl`: archive, assets, CST scan, DB verification, API smoke testing and transaction backups (the chain-vs-database audit `opsctl validate-chain` is wired directly in `cmd/opsctl`) |
| `internal/model` | Domain types and API response structs (`cosmicgame`, `randomwalk`, `chaoszero`) |
| `internal/timefmt` | Human-readable calendar-duration rendering (frozen v1 formats) |
| `internal/freezer` | Geth freezer/ancient store readers |
| `internal/notify` | Twitter (`tweets`) and WhatsApp (`wanotif`) clients, the unified RandomWalk bot (`rwbot`) and the URL watchdog (`urlalarm`) |
| `internal/srvmonitor` | Terminal server-monitoring engine (monitors, alarm tracker, layout; termbox UI in `termboxui`) |
| `internal/testdb` | Disposable migrated Postgres for integration tests (local server via `TEST_PGSQL_URL`, or testcontainers) |
| `contracts/` | abigen-generated Go bindings (`bindings.gen.go` per package, regenerated from committed `buildjson/` artifacts with the go.mod-pinned abigen — see `contracts/README.md`) |
| `db/migrations` | goose schema migrations — the source of truth for the schema |
| `deploy/` | Dockerfile, systemd units |
| `faq-bot/` | Separate Python/Next.js RAG stack, proxied by apiserver |
| `docs/` | This documentation, OpenAPI spec, ADRs |

## Key design decisions

The ongoing modernization roadmap (test-first rewrite to idiomatic Go, API v2)
is tracked in [MODERNIZATION.md](MODERNIZATION.md).

Recorded as ADRs in [docs/adr/](adr/):

- **ADR-0001** — single Go module, `cmd/` + `internal/` layout.
- **ADR-0002** — database layer strategy: pgx/v5 driver, goose migrations,
  hand-written pgx queries (the interim sqlc scaffolding was retired when
  Phase 1 completed).
- **ADR-0003** — JSON-only API: the server-rendered `/black/*` HTML explorer
  was removed; frontends consume the JSON API.
- **ADR-0004** — mutating endpoints require a shared-secret header and fail
  closed; all routes are rate limited per client IP.
- **ADR-0005** — OpenAPI-first API v2 with generated strict stdlib handlers,
  opaque cursor pagination, RFC 9457 errors, and traffic-gated v1 retirement.
- **ADR-0006** — coverage policy: canonical handwritten-production metrics,
  generated/test-only exclusions, ratcheted floors and the ≥95% changed-code
  commit gate.
- **ADR-0007** — HTTP edge: global gzip compression and weak-ETag
  conditional requests in the middleware chain, transport-level headers.
- **ADR-0008** — v2 write conventions: POSTs with typed 201 bodies,
  RFC 9457 problem details, spec-declared auth headers and per-operation
  rate limits.
- **ADR-0009** — v2 bid moderation: bounded active-ban resources, canonical
  bidder resolution, database-enforced uniqueness and DELETE for removal.
- **ADR-0010** — transactional ingestion: one database transaction per
  block commits its rows, domain writes and processing watermark together,
  via a context-scoped querier and a transaction-aware address cache.
- **ADR-0011** — NFT art traits: ingest first, serve from the database,
  freeze at imprint.
- **ADR-0012** — V3 mechanics migration: one indexer for all game
  generations, with version-discriminated decoding where V3 repurposes an
  existing event shape.

## Databases and schemas

Everything lives in one PostgreSQL database (default schema `public`):

- **Layer-1 tables** (`block`, `address`, `transaction`, `evt_log`,
  `evt_topic`) store raw chain data with RLP payloads for replay/verification.
- **CosmicGame tables** (`cg_*`) hold decoded V1–V4 events,
  trigger-managed aggregates, normalized `cg_bid_reward` shares and the
  event-less `cg_live_state_updates` audit. Later migrations add the V3.1
  CST decline multiplier (00029/00030/00032), previously missing event
  tables (00031), event-audit gap fixes (00034), ingested art traits
  (`cg_token_traits`, 00036, ADR-0011), the chat revision bookkeeping
  with its triggers (`cg_chat_revision`, 00037–00038) and the V4
  art-auction and ChaosZero-funding event tables (00040, one table per
  event — see [art-auction.md](art-auction.md)).
- **RandomWalk tables** (`rw_*`) hold mints, the shared multi-collection
  marketplace activity used by both NFT APIs, the Elo-style ranking
  state and the inherited OpenZeppelin ERC-721 events (00035).
- **ChaosZero tables** (`cz_*`, 00039) hold the prediction-market events —
  one table per market/vault/ERC-1155 event — plus the contract registry
  and the ETL watermark (see [chaoszero.md](chaoszero.md)).
- **Archive tables** (`arch_*`) mirror pruned historical data recovered from
  geth freezer files.

Schema changes are goose migrations in `db/migrations`; never edit the schema
manually. `make migrate-up` applies them; `internal/testdb` applies them to
throwaway containers in integration tests, so every migration is exercised by
CI.

## Observability

- `GET /healthz` — liveness; `GET /readyz` — readiness (DB ping).
- Prometheus metrics and pprof on the private `METRICS_ADDR` listener.
- Request metrics: `rwcg_http_requests_total` (labelled by route template,
  status class and `deprecated` — the v1-membership flag the sunset gate
  reads; see docs/operations.md) and `rwcg_http_request_duration_seconds`
  (labelled by route template).
- `loganomaly` atomically publishes a `#TS=` heartbeat on every generation;
  srvmonitor strips it, displays freshness and alarms when the feed exceeds
  `ANOMALY_STALE_SECS`. A hardened systemd timer owns the five-minute
  one-shot schedule.

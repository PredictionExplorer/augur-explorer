# RWCG Backend

Backend for the **CosmicGame**, **RandomWalk** and **ChaosZero** blockchain
applications on Arbitrum. It indexes their smart-contract events into
PostgreSQL and serves the data through a JSON API, with notification bots and
operational tooling around the core.

- **CosmicGame** (cosmicsignature.com): a round-based bidding game — ETH/CST
  bids on a Dutch auction, V1–V4 mechanics, a main prize clock extended by
  each bid, raffles, special prizes (Endurance Champion, Chrono Warrior),
  multi-NFT minting, staking rewards, charity donations, and Cosmic Signature
  views over the shared marketplace. The V4 upgrade adds an art-auction
  module — eight extra NFTs per round minted into a dedicated contract and
  sold through anti-snipe English auctions
  ([docs/art-auction.md](docs/art-auction.md)).
- **RandomWalk** (randomwalknft.com): a generative NFT collection with a
  built-in marketplace, on-chain token naming, and an Elo-style community
  ranking game.
- **ChaosZero**: a CST-denominated prediction market — eight independent
  yes/no questions per round, ERC-1155 outcome positions, per-round
  settlement with a payout vault, and (from V4) a per-cycle CST funding
  stream from the game ([docs/chaoszero.md](docs/chaoszero.md)).

## Architecture

```
Arbitrum RPC ──► cg-etl / rw-etl / cz-etl ──► PostgreSQL ──► apiserver ──► frontends
                        (indexers)           (goose-managed)   (JSON API)
```

See [docs/architecture.md](docs/architecture.md) for the full picture,
[docs/openapi-v2.yaml](docs/openapi-v2.yaml) for the canonical v2 contract,
[docs/openapi.yaml](docs/openapi.yaml) for the frozen (deprecated) v1
contract with [docs/api-v2-migration.md](docs/api-v2-migration.md) mapping
every v1 path to its replacement, and [docs/adr/](docs/adr/) for the key
design decisions.

## Quick start

Prerequisites: Go 1.26+ and a PostgreSQL server (any local install works;
Docker is optional — `docker compose up -d db migrate` is just one way to
get one).

```bash
# 1. Database: point the PGSQL_* / DATABASE_URL variables at your server
#    and apply migrations (or use the optional compose service:
#    docker compose up -d db migrate)

# 2. Configuration
cp .env.example .env          # set RPC_URL; see the file for all variables
export $(grep -v '^#' .env | xargs)

# 3. Build and run
make build
./bin/apiserver               # JSON API on :8080
./bin/cg-etl                  # CosmicGame indexer
./bin/rw-etl                  # RandomWalk indexer
./bin/cz-etl                  # ChaosZero indexer
```

Optionally, everything in containers: `docker compose --profile etl up`.

## Repository layout

| Path | Purpose |
|------|---------|
| `cmd/` | One directory per binary: `apiserver`, `cg-etl`, `rw-etl`, `cz-etl`, `apiexplorer`, `notibot`, `freezer-scan`, `srvmonitor`, CLIs (`cgctl`, `rwctl`, `opsctl`), ... |
| `internal/` | Shared packages: `api` (handlers), `store` (database + collection-scoped marketplace), `indexer`, `model`, `freezer`, `notify`, `testdb` |
| `contracts/` | Generated abigen contract bindings (reproducible via `make generate`; see `contracts/README.md`) |
| `db/migrations/` | goose schema migrations (source of truth for the schema) |
| `scripts/` | Operational SQL validators (`validate-db.sql`, `validate-stats.sql` — also run by the integration suite) and the V4 upgrade-rehearsal kit |
| `deploy/` | Dockerfile and systemd units |
| `docs/` | Architecture, operations runbook, OpenAPI spec, ADRs |
| `faq-bot/` | Separate Python/Next.js RAG FAQ service (proxied by apiserver) |

## Development

```bash
make generate          # regenerate OpenAPI v2 models/server + contract bindings
make test              # unit tests (race detector)
make test-integration  # + real Postgres (TEST_PGSQL_URL server, or testcontainers)
make coverage-check    # enforced global + changed-code coverage policy
make hooks-install     # install the staged pre-commit policy hook
make lint              # golangci-lint
make help              # all targets
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for code standards and
[docs/operations.md](docs/operations.md) for deployment and maintenance.

The codebase is undergoing a tracked, test-first modernization to fully
idiomatic Go with a redesigned v2 API — the roadmap, checklists, and current
status live in [docs/MODERNIZATION.md](docs/MODERNIZATION.md).

## License

Proprietary.

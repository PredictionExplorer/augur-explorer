# ChaosZero (prediction market)

This document describes how the backend indexes and serves the ChaosZero
prediction market: the contract topology, the market mechanics as they appear
in the indexed data, the event-to-table mapping, and the API surface. The
module's V4 tie-in to the CosmicGame — the game funds the market each cycle —
is described from the game's side in [art-auction.md](art-auction.md); this
page covers the market itself.

## Contract topology

Three contracts are involved, all **immutable singletons** — no proxy, no
owner (production deployment of 21 October 2026, Arbitrum One block
517037317):

- **IndependentOutcomeMarket** (`0x2BC4759A2b44e1197EAdc4E035Eb8c52299658d2`)
  runs the market: rounds of eight independent yes/no questions, CST as the
  cash token, ERC-1155 position tokens.
- **OutcomeSettlementVault** (`0x60F79aF7378Dc06F7747827446b32157c796dd3e`)
  is deployed by the market's constructor; it holds the collateral escrowed
  for winning claims at settlement and pays them out.
- The **outcome source** (`0x099c29624E05506582655417344A17FB71c9d138`)
  supplies answers; it emits no events and is registered only for address
  joins.

The addresses are pinned in the one-row `cz_contracts` registry (so the ETL
needs no RPC read at startup). A future redeployment is an address change in
that registry, not a schema change — every event table carries
`contract_aid`.

## Market mechanics

As recorded by the events: each round opens with `RoundInitialized` and is
funded by `RoundFunded`, whose row separates the caller's own CST (`donated`),
swept unsolicited CST transfers (`transfers_used`) and the previous round's
carry (`carry_used`), split across the eight question pools
(`allocations[8]`). Traders buy and sell positions on individual questions
(`Trade`: `cash` is CST in/out, `units` the position tokens out/in), split
CST into complete YES/NO sets on one question (`PositionSplit`) and merge
matched pairs back to CST across all eight questions (`PositionsMerged`).
Positions are ERC-1155 tokens whose id encodes
`(roundId << 4) | (question << 1) | yes`.

Outcomes can become known mid-round (`AnswersObserved`). `RoundSettled`
resolves the cycle — bit *q* of `values_mask` is question *q*'s outcome — at
which point the collateral owed to winning positions is escrowed into the
vault (`CycleEscrowed`) and the rest carries into the next round's funding.
Winners redeem via `Claimed` on the market, paid out by the vault (`Paid`).

From the V4 upgrade on, the CosmicGame funds the market with 8000 CST per
cycle: the game proxy emits `ChaosZeroCycleFunded` (indexed game-side into
`cg_chaos_zero_cycle_funded` — see [art-auction.md](art-auction.md)), and the
transferred CST shows up market-side as `transfers_used` when the next round
is funded.

## Indexing

`cmd/cz-etl` is the module's indexer: the shared process skeleton (typed
configuration, logger, RPC client, store, metrics, indexing engine) lives in
`internal/etlapp`, and the binary contributes only the wiring — the contract
bootstrap from `cz_contracts`, the handler set of
`internal/indexer/chaoszero` and the `cz_proc_status` watermark adapter
(whose `last_block` defaults to the block before deployment, so a fresh
database starts scanning there instead of at block zero). Because the
contracts are immutable singletons, there is no contract-parameter drift
audit and no implementation discovery: `cz-etl` is the simpler `cmd/rw-etl`
shape, not the `cmd/cg-etl` one.

`internal/indexer/chaoszero` holds one decode/store pair per event. The
bindings are generated into `contracts/chaoszero`; the topic-hash constants
in `topics.go` are pinned against the ABI by
`TestRegistryConstantsMatchABIEventIDs`. The events map to one table each
(migration `db/migrations/00039_chaoszero_schema.sql`) with the canonical
event-table column set — `evtlog_id REFERENCES evt_log ON DELETE CASCADE` so
a reorg rollback cascades, `UNIQUE(evtlog_id)` so writes are idempotent:

| Event (emitter) | Table |
|---|---|
| `RoundInitialized` (market) | `cz_round_initialized` |
| `RoundFunded` (market) | `cz_round_funded` |
| `Trade` (market) | `cz_trade` |
| `PositionSplit` (market) | `cz_position_split` |
| `PositionsMerged` (market) | `cz_positions_merged` |
| `RoundSettled` (market) | `cz_round_settled` |
| `Claimed` (market) | `cz_claim` |
| `AnswersObserved` (market) | `cz_answers_observed` |
| `CycleEscrowed` (vault) | `cz_cycle_escrowed` |
| `Paid` (vault) | `cz_paid` |
| `TransferSingle` / `TransferBatch` (ERC-1155) | `cz_position_transfer` |
| `ApprovalForAll` (ERC-1155) | `cz_approval_for_all` |

A `TransferBatch` of *n* ids yields *n* `cz_position_transfer` rows sharing
one `evtlog_id`, distinguished by `batch_index`; the encoded position id is
decoded into round/question/yes columns at store time, and `RoundSettled`'s
`values_mask` is likewise stored both packed and unpacked (`answers`).

Like the art-auction module (and unlike the game's trigger-maintained
`cg_bidder`/`cg_glob_stats`), the schema keeps **no trigger-maintained
aggregates**: summaries such as trader profit rankings and per-question odds
are computed on demand from the event tables.

## API surface

`internal/api/chaoszero` serves 20 routes under `/api/chaoszero/` (specified
in [openapi.yaml](openapi.yaml)): `contracts`, `statistics`, rounds
(`rounds/list`, `rounds/info/{round_num}` with per-question odds), trades
(`trades/list`, `trades/by_round`, `trades/by_user`), the profit-ranked
`traders/list`, and paginated lists over the remaining event tables
(`funding`, `splits`, `merges`, `settlements`, `claims` — also by user —,
`answers`, `escrows`, `payouts`, `transfers` — also by user —, `approvals`).

The module mirrors the RandomWalk module shape (an injected API value, v1
`{"status":1,"error":"",...}` envelope). It was added after the v1 freeze
and sits entirely outside the deprecated v1 surface:
`internal/api/policy/deprecation.go` only marks `/api/cosmicgame/` and
`/api/randomwalk/` paths, so ChaosZero responses carry no
`Deprecation`/`Sunset` headers and are not retired by the ADR-0005 gates.

The apiexplorer dashboard renders the module as the `cz_*` pages plus a
module home (`cmd/apiexplorer/templates/chaoszero/`): rounds and round
detail, trades, traders, funding, splits, merges, settlements, claims,
answers, escrows, payouts, transfers, approvals and the contract registry.

## Validation and testing

- **`cmd/czmigratecheck`** applies every goose migration to a scratch
  database named by `CZCHECK_DSN` (validating new migrations without
  docker); with `CZCHECK_INSERTS=1` it also exercises the ChaosZero insert
  parameter shapes.
- **`scripts/validate-db.sql`** covers the game side of the tie-in: V4
  detection treats the art-auction and ChaosZero-funding tables
  all-or-nothing, and the decode-coverage section reconciles
  `cg_chaos_zero_cycle_funded` against its `ChaosZeroCycleFunded` logs.
  There is no ChaosZero-side SQL validator yet — the `cz_*` tables are
  covered by the Go suites instead.
- The handler, store and API layers run under the usual Go integration
  suites against `internal/testdb`, over the
  `internal/testfixtures/seed/04_chaoszero.sql` fixture (a fully settled
  round — fund, trade, split, merge, observe, settle, escrow, claim,
  payout — plus an open round funded partly by the first round's carry).

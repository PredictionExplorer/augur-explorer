# Art auction (Cosmic Signature V4)

This document describes how the backend indexes and serves the V4 art-auction
module: the contract topology, the dynamic contract-watching mechanism, the
event-to-table mapping, the API surface, and how the validators prove the
indexed data consistent. The contract-side design lives in the monorepo
(`Cosmic-Signature/docs/v4-art-auction-upgrade.md`); the frontend view lives
in `axiomzero/README.md` ("V4 artwork auctions"). This page covers the
backend only.

## Contract topology

Two contracts are involved:

- **CosmicSignatureGameV4** (the upgradeable game proxy) emits the *wiring*
  events: it announces the auction contract (`ArtAuctionConfigured`, set by
  `initializeV4` or a later upgrade), announces opening-bid changes
  (`ArtAuctionOpeningBidChanged`), mints eight extra Cosmic Signature NFTs
  into the auction contract's custody when each round is claimed
  (`ArtAuctionNftsMinted`, alongside `MainPrizeClaimed`), and funds the
  ChaosZero market with 8000 CST per cycle (`ChaosZeroCycleFunded`).
- **CosmicSignatureArtAuction** is **not upgradeable**. Replacing it means
  deploying a new contract and announcing it through a game upgrade's
  initializer. Lots registered with an old auction contract keep living
  there until settled, delivered and forwarded — so the ETL must keep
  watching every auction contract the game has ever announced, forever.

Auction mechanics, as enforced by the contract and re-derived by the
validators: each claimed V4 round registers one batch of 8 lots
(`AuctionBatchRegistered`); lots become eligible exactly 7 days after
registration; the opening bid is frozen per batch; the first funded offer
opens a 48-hour window; raises must exceed the current total by at least 10%
(rounded up to whole wei); bids inside the last 10 minutes extend the close
(anti-sniping); outbid collectors get a pull-based refund credit; settlement
records the winner, delivery sends the NFT to the winner's chosen address,
and the winning price is forwarded back into the game via `donateEth` (it
shows up as an `EthDonated` row from the auction contract in the same
transaction).

## Indexing

### Dynamic contract set

Before the V4 upgrade the watched set is empty and the whole module is
dormant. From the upgrade on, `internal/indexer/cosmicgame/art_auctions.go`
keeps the set of auction contracts current, mirroring the historic
`PrizesWallet` pattern:

- **Seeded at startup** from the indexed `ArtAuctionConfigured` history
  (`cg_art_auction_configured`).
- **Grown at runtime** by `storeArtAuctionConfigured`: a new address fires
  the `SetOnNewArtAuction` callback, which `cmd/cg-etl` uses to add the
  address to the engine's `FilterLogs` set.
- **Announcement-window backfill.** The announcement and the contract's
  first events can land in the same engine fetch batch, whose `FilterLogs`
  call ran before the address joined the set. `BackfillArtAuctionEvents`
  closes that window after the batch commits, and `RecoverArtAuctionEvents`
  repeats the pass at startup (idempotent, bounded by a 50 000-block
  lookahead), repairing a crash between an announcement landing and its
  after-commit backfill finishing.

### Decode and store

`internal/indexer/cosmicgame/handlers_artauction.go` holds one decode/store
pair per event. The ABIs are the hand-written fragments in
`contracts/cosmicgame/v4abi.go`; the topic constants in `topics.go` are
pinned against them by tests. Twelve events map to twelve tables (migration
`db/migrations/00040_cosmicgame_v4.sql`), one table per event with the
canonical `cg_*` event-table column set — `evtlog_id REFERENCES evt_log ON
DELETE CASCADE` so a reorg rollback cascades, `UNIQUE(evtlog_id)` so writes
are idempotent:

| Event (emitter) | Table |
|---|---|
| `ArtAuctionConfigured` (game) | `cg_art_auction_configured` |
| `ArtAuctionOpeningBidChanged` (game) | `cg_adm_art_auction_opening_bid` |
| `ArtAuctionNftsMinted` (game) | `cg_art_auction_nfts_minted` |
| `ChaosZeroCycleFunded` (game) | `cg_chaos_zero_cycle_funded` |
| `AuctionBatchRegistered` | `cg_art_auction_batch` |
| `AuctionBidPlaced` | `cg_art_auction_bid` |
| `AuctionRefundCredited` | `cg_art_auction_refund_credited` |
| `AuctionRefundWithdrawn` | `cg_art_auction_refund_withdrawn` |
| `AuctionSettled` | `cg_art_auction_settled` |
| `AuctionNftDelivered` | `cg_art_auction_nft_delivered` |
| `AuctionProceedsForwarded` | `cg_art_auction_proceeds` |
| `AuctionSurplusForwarded` | `cg_art_auction_surplus` |

In `cg_art_auction_bid`, `amount` is the bidder's total standing bid,
`eth_paid` the ETH sent with that transaction (lower on a self-raise), and
`end_at` the deadline after any anti-sniping extension.

**No trigger-maintained aggregates — by design.** The game's bid tables use
PostgreSQL triggers to keep `cg_bidder`/`cg_glob_stats` cheap to read, but
the auction module deliberately does not: a cycle produces about 8 lots, a
lot's lifecycle spans rounds (eligible ~7 days after the claim, settled 48+
hours later, proceeds later still), and counter drift is an expensive bug
class. Summaries are computed on demand from the event tables; everything is
backfillable, so a materialized view can be added later if a query is ever
measured slow.

## API surface

`internal/api/cosmicgame/api_cosmicgame_artauction.go` serves 16 routes
under `/api/cosmicgame/art_auction/` (specified in
[openapi.yaml](openapi.yaml)): paginated lists over each event table
(batches, bids — also by NFT and by user —, settlements, deliveries, refunds
credited/withdrawn, proceeds, minted, configured, surplus) plus three
derived summaries computed per request:

- `lot/info/{nft_id}` — one lot's lifecycle summary (batch terms, bidding
  state, refunds, settlement, delivery, proceeds); the auction counterpart
  of `round/info`.
- `user/info/{user_addr}` — one address's auction activity summary; the
  auction counterpart of `user/info`. An address the indexer never saw
  answers all zeros.
- `bid/info/{evtlog_id}` — one bid with its lot context (position,
  raised/outbid offers, refund credit, conclusion); the auction counterpart
  of `bid/info`.

The custody lots also surface in the token-provenance endpoints: the v2
token list/detail/traits responses and the v1 `cst/*` routes resolve a
Cosmic Signature NFT's mint source by matching prize events, and tokens in
an `ArtAuctionNftsMinted` range report the `artAuction` mint type
(`CosmicSignatureMintType` in [openapi-v2.yaml](openapi-v2.yaml)) instead of
a prize family.

Although these paths live under the v1-style prefix, they are **not part of
the frozen, deprecated v1 surface**: `internal/api/policy/deprecation.go`
exempts `/api/cosmicgame/art_auction/` (like the ChaosZero module and the
FAQ proxy, which were also added after the v1 freeze), so the routes carry
no `Deprecation`/`Sunset` headers and are not retired by the ADR-0005 gates.

The apiexplorer dashboard renders the whole module as the `aa_*` pages
(`cmd/apiexplorer/templates/cosmicsignature/aa_*.html`): batches, bids,
per-bid detail, lot detail, user summary, settlements, deliveries, refunds,
proceeds, minted, surplus and the configured-contract history.

## Validation

- **`scripts/validate-db.sql`** detects the V4 schema all-or-nothing (a
  half-applied migration 00040 is an error), asserts decode coverage (every
  indexed log with an art-auction topic must have its row in the matching
  table), and re-derives the contract rules from the indexed data in
  SECTION K — 23 invariants including: every `ArtAuctionNftsMinted` has its
  `AuctionBatchRegistered` and vice versa; one batch per round per contract,
  exactly 8 lots; eligibility exactly 7 days after registration; first
  offer meets the opening bid; raises meet the ceil-10% minimum; `eth_paid`
  equals the escrow delta; the first offer opens a 48-hour window and
  anti-snipe extensions follow the 10-minute rule; every outbid books the
  exact refund credit in the same transaction; withdrawals empty the whole
  credit balance; one conclusion/delivery/proceeds record per lot, winner-
  and amount-exact.
- **`scripts/validate-stats.sql`** sets the auction-custody NFTs aside in
  its mint-count recomputation (they are minted to the auction contract and
  awarded to nobody), via a schema-conditional shim so the script still runs
  on pre-V4 databases.
- **`opsctl validate-chain`** has no auction-specific live-state check yet;
  event completeness for the auction contracts is covered by the generic
  log-parity options and `opsctl tx-collector verify`, and the per-token
  `ownerOf()` reconciliation treats auction-held tokens as a recognized
  owner class.

## Local testing

`scripts/v4-upgrade-rehearsal/` (see its README) rehearses the full V3→V4
upgrade on a local Hardhat node, including the `ArtAuctionConfigured`
announcement path, the ETL's auto-watch/backfill and the version-slot
detection (`internal/gamever`, which reads the ERC-7201 Initializable
reinitializer counter from the proxy's storage).

The Go integration suites cover the module end to end against
`internal/testdb`: `internal/testfixtures/seed/05_artauction.sql` seeds a
full Section-K-clean auction lifecycle (batch, competing bids with a
dethrone, refund credit and withdrawal, anti-snipe extension, settlement,
delivery, proceeds, surplus, and the eight custody mints); the indexer tests
replay that lifecycle through the production decode/store pipeline and
exercise the watch-set growth and the backfill/recovery paths; the store and
API-parity tests pin every query and route against golden files. The SQL
validators themselves also run under the integration suite — a clean pass on
the empty schema and on the fixture, plus mutation cases proving the
Section K checks actually fire.

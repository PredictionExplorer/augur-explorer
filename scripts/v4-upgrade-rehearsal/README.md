# V4-upgrade rehearsal (local Hardhat)

Dress-rehearses the mainnet V3 → V4 upgrade on a local Hardhat node so the
backend (cg-etl, apiserver) and the frontend can be watched while the upgrade
happens. Successor of `scripts/deploy-v3-on-running-node.bash` (the V3-era
development deployment) and of `cmd/cgctl/dev-scripts/fork-v3-rehearsal.sh`
(the V2 → V3 fork rehearsal).

What the rehearsal does, in mainnet order:

1. **Stage 1** (`rehearsal.bash` → `rehearsal-stage1-deploy-v3.js`): fresh
   Hardhat node on port **8545** (the regular playground on 8545 is untouched);
   deploys V1 from the Cosmic-Signature repo's `codebase-snapshots` artifacts,
   completes round 0 (bid + main-prize claim), upgrades the proxy to V2 then V3
   (each `reinitialize`), then completes round 1 ON V3 and activates round 2.
   The V3-played round is required: V4 derives the ETH Dutch-auction opening
   price from the previous round's first-bid raffle weight, which rounds played
   on V2- leave at zero (Comment-202612176) — without it the first post-upgrade
   `getNextEthBidPrice()` hits `assert(ethDutchAuctionOpeningPrice_ > 0)`
   (panic 0x1) in an `ENABLE_ASSERTS` build. The game is then exactly where
   mainnet will be on upgrade day: live on V3 with V3-played history behind it.
2. **Observers**: the regular local `cosmicgame` DB is wiped and re-created,
   and the usual cg-etl + apiserver + frontend are pointed at the rehearsal
   chain (see below).
3. **Stage 2** (`rehearsal-stage2-upgrade-v4.js`): requires a bid-less round
   (claim first otherwise); defers round activation (maintenance window),
   upgrades the proxy to `CosmicSignatureGameV4` with `call: "reinitialize"`
   (emits `Upgraded` + `Initialized(4)`), deploys a fresh `PrizesWalletV2` and
   calls `setPrizesWallet` (emits `PrizesWalletAddressChanged`), enables the
   wallet's assert bypass until its first claim (Comment-202610038), and
   reactivates the round. This mirrors
   `test/src/GameV4UpgradeTestHelpers.js::upgradeGameToV4`.
4. `rehearsal-test-bid.js` places one post-upgrade ETH bid (V4's three-argument
   `bidWithEth`) to prove the game is playable and the ETL keeps indexing.

## Prerequisites

- A Cosmic-Signature worktree at the V4 branch (`origin/20261109_v4` or later),
  e.g. `git worktree add ../rehearsal-v4 origin/20261109_v4`, with
  `npm ci` done and these scripts copied into its `scripts/` folder.
- Rehearsal-only edits to that worktree's `hardhat.config.js`,
  `hardhat_on_localhost` entry:
  `url: "http://localhost:8545/"` (already the default from upstream commit
  `692ad7d1` on; only older pins need the edit), `initialDate: "2017-01-01"`
  (`loadFixtureDeployContractsForTesting` warps the chain 10 years past it),
  `gas: 30_000_000` (asserted by `hackPrepareHardhatCoverageOnceIfNeeded`).
  Stage 1 handles the upstream rename of `src/CodebaseSnapshotTestHelpers.js`
  to `CodebaseSnapshotTestingHelpers.js` (commit `57a6f817`) automatically.
- `npx hardhat compile` once, with the runner env (next item).
- Every hardhat invocation needs the runner env:
  `HARDHAT_MODE_CODE=2 ENABLE_HARDHAT_PREPROCESSOR=true ENABLE_ASSERTS=true ENABLE_SMTCHECKER=1`.
- Stages 1 and 2 must share one fresh `TMPDIR` (the OpenZeppelin upgrades
  manifest lives there; a stale one makes `upgradeProxy` reuse old addresses).
  `rehearsal.bash` creates it and prints it.

## Backend + frontend wiring

Uses the regular local setup: the `cosmicgame` user's default database
(`cosmicgame`), the usual ETL/apiserver env, the usual frontend config.
Stop the ETL and apiserver first — then, as the `cosmicgame` user:

```bash
# DB: wipe + recreate the schema in the default database, register the contracts
cd backend-v4/db && ./db-recreate.sh | psql -q
psql < ../scripts/v4-upgrade-rehearsal/register-contracts.sql

# ETL + apiserver: the standard local env (RPC_URL=http://127.0.0.1:8545,
# PGSQL_DATABASE=cosmicgame, HTTP_PORT=9090), started the usual way.
# Keep the ETL terminal visible during stage 2.

# Frontend (Cosmic-Signature-frontend; app pins npm, not pnpm)
. ~/configs/cosmic-front-local.env   # RPC 8545, API 9090, mechanics version 3
npm run dev
```

## What to verify after stage 2

- ETL log: `Upgraded` (new implementation, auto-watched + backfilled),
  `Initialized version=4`, `PrizesWalletAddressChanged` → "new prizes wallet"
  (auto-watched + backfilled); `cg_adm_prizes_wallet_addr` gains a row.
- The ERC-7201 Initializable slot of the proxy reads 4 (the `gamever` package's
  primary detection — `internal/gamever/gamever.go`).
- Frontend keeps serving; a post-upgrade bid (`rehearsal-test-bid.js`) shows up
  in the ETL log and the API.

## Rehearsal-chain anachronism: "V3" already carries V4 getter names

Upstream commits `c6be6c76`/`eea4ba7e` refreshed the codebase snapshots with
the V4 Dutch-auction renames, so the rehearsal chain's V3 exposes
`ethDutchAuctionEndingPriceDivisor`/`cstDutchAuctionOpeningPriceMinLimit` —
unlike mainnet V3, which has the original
`ethDutchAuctionEndingBidPriceDivisor`/`cstDutchAuctionBeginningBidPriceMinLimit`
selectors (verified against the live proxy on 2026-12-29). Consequences,
pre-upgrade only: the ETL's startup drift audit logs two
"parameter skipped … reverted without a reason" warnings for those parameters,
and the apiserver's V3 configuration snapshot can't fully populate. Harmless
for the rehearsal (both resolve once stage 2 flips the chain to V4), and not a
backend bug — production V3 answers the old selectors.

## Live-node quirks the scripts already compensate for

(the test helpers assume the in-process network)

- `eth_call`/`estimateGas` run against the latest block, so an immediate bid
  after the fixture can be "before activation" → stage 1 bumps time 30 s, and
  stage 2 does the same after reactivating the round (in an `ENABLE_ASSERTS`
  build, `getNextEthBidPrice()` reverts with panic 0x1 while inactive, which
  would make `rehearsal-test-bid.js` fail).
- An immediate implementation-slot read can race the just-sent upgrade
  transaction → both stages poll the EIP-1967 slot until it changes instead of
  asserting one read.
- One stage-1 run per fresh node: the fixture's absolute `initialDate`-based
  warp refuses chains already past it.

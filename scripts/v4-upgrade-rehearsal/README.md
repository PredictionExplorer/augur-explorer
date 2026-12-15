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
   (each `reinitialize`), activates round 1. The game is then exactly where
   mainnet will be on upgrade day: live on V3 with history behind it.
2. **Observers**: a fresh `cosmicgame_rehearsal` DB + a second cg-etl +
   apiserver (port 9092) + the frontend (port 4700) are pointed at the
   rehearsal chain (see below).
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
  `url: "http://localhost:8545/"`, `initialDate: "2017-01-01"`
  (`loadFixtureDeployContractsForTesting` warps the chain 10 years past it),
  `gas: 30_000_000` (asserted by `hackPrepareHardhatCoverageOnceIfNeeded`).
- `npx hardhat compile` once, with the runner env (next item).
- Every hardhat invocation needs the runner env:
  `HARDHAT_MODE_CODE=2 ENABLE_HARDHAT_PREPROCESSOR=true ENABLE_ASSERTS=true ENABLE_SMTCHECKER=1`.
- Stages 1 and 2 must share one fresh `TMPDIR` (the OpenZeppelin upgrades
  manifest lives there; a stale one makes `upgradeProxy` reuse old addresses).
  `rehearsal.bash` creates it and prints it.

## Backend + frontend wiring

```bash
# DB (drop + schema + contract registry; addresses from scripts/rehearsal-report.json)
psql -U cosmicgame -h 127.0.0.1 -d postgres \
  -c "DROP DATABASE IF EXISTS cosmicgame_rehearsal;" \
  -c "CREATE DATABASE cosmicgame_rehearsal OWNER cosmicgame;"
db/db-recreate.sh | psql -q -U cosmicgame -h 127.0.0.1 -d cosmicgame_rehearsal
# INSERT INTO cg_contracts (...) VALUES (<report addresses>, implementation_addr = V3 impl);

# Second ETL + apiserver (built from the current backend tree)
RPC_URL=http://127.0.0.1:8545 PGSQL_HOST=127.0.0.1:5432 PGSQL_USERNAME=cosmicgame \
  PGSQL_PASSWORD=cosmicgamedb PGSQL_DATABASE=cosmicgame_rehearsal ./cg-etl
#   ... same env plus HTTP_PORT=9092 for ./apiserver

# Frontend (Cosmic-Signature-frontend; app pins npm, not pnpm)
. ~/configs/cosmic-front-rehearsal.env   # RPC 8545, API 9092, mechanics version 3
npm run dev -- -p 4700
```

## What to verify after stage 2

- ETL log: `Upgraded` (new implementation, auto-watched + backfilled),
  `Initialized version=4`, `PrizesWalletAddressChanged` → "new prizes wallet"
  (auto-watched + backfilled); `cg_adm_prizes_wallet_addr` gains a row.
- The ERC-7201 Initializable slot of the proxy reads 4 (the `gamever` package's
  primary detection — `internal/gamever/gamever.go`).
- Frontend keeps serving; a post-upgrade bid (`rehearsal-test-bid.js`) shows up
  in the ETL log and the API.

## Live-node quirks the scripts already compensate for

(the test helpers assume the in-process network)

- `eth_call`/`estimateGas` run against the latest block, so an immediate bid
  after the fixture can be "before activation" → stage 1 bumps time 30 s.
- An immediate implementation-slot read can race the just-sent upgrade
  transaction → both stages poll the EIP-1967 slot until it changes instead of
  asserting one read.
- One stage-1 run per fresh node: the fixture's absolute `initialDate`-based
  warp refuses chains already past it.

# RWCG Backend Documentation

This document describes the backend architecture for the RWCG (RandomWalk + CosmicGame) platform, covering the database schema, ETL processes, contract-to-database mapping, and API layer. The same backend also hosts the **ChaosZero** prediction-market module (`cz_*` tables, `cmd/cz-etl`, `/api/chaoszero/`); its schema, event mapping and API are documented separately in [chaoszero.md](chaoszero.md) and only summarized here.

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Database Schema](#database-schema)
3. [ETL Process](#etl-process)
4. [Contract Event Mapping](#contract-event-mapping)
5. [API Layer](#api-layer)

---

## Architecture Overview

The backend consists of three main components:

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Blockchain    │────▶│   ETL Process   │────▶│   PostgreSQL    │
│   (Ethereum)    │     │   (Go service)  │     │   Database      │
└─────────────────┘     └─────────────────┘     └────────┬────────┘
                                                         │
                                                         ▼
                                                ┌─────────────────┐
                                                │   Web Server    │
                                                │  (net/http API) │
                                                └─────────────────┘
```

### Components

| Component | Location | Purpose |
|-----------|----------|---------|
| ETL - CosmicGame | `cmd/cg-etl/` | Processes CosmicGame contract events |
| ETL - RandomWalk | `cmd/rw-etl/` | Processes RandomWalk contract events |
| Web Server | `cmd/apiserver/` + `internal/api/` | REST API serving data to frontend |
| FAQ Proxy | `internal/api/faq/` | Proxies FAQ queries to the Python `faq-bot/` service |
| Database Layer | `internal/store/` | pgx-native PostgreSQL pool and domain queries |
| SQL Schema | `db/migrations/` | goose schema migrations |
| Contracts | `contracts/` | ABI definitions for smart contracts |

---

## Database Schema

The database is organized into three schemas:

### 1. Layer1 Schema (Blockchain Infrastructure)

Core tables for storing raw blockchain data.

#### Core Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `block` | Block headers | `block_num`, `ts`, `block_hash`, `parent_hash` |
| `address` | Ethereum addresses | `address_id`, `addr` (unique) |
| `transaction` | Transaction records | `id`, `block_num`, `from_aid`, `to_aid`, `tx_hash` |
| `tx_input` | Transaction input data | `tx_id`, `data` (hex-encoded) |
| `evt_log` | Raw event logs (RLP-encoded) | `id`, `tx_id`, `topic0_sig`, `log_rlp` |
| `evt_topic` | Indexed event parameters | `evtlog_id`, `pos`, `value` |

#### Metadata Tables

| Table | Purpose |
|-------|---------|
| `abi_funcs` | Function signature registry |
| `abi_events` | Event signature registry |
| `last_block` | Last processed block number |
| `contract_addresses` | Platform contract addresses |
| `chain_reorg` | Chain reorganization tracking |

### 2. CosmicGame Schema

Game event and statistics tables. Most tables reference `evt_log(id)` for traceability.

#### Prize Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_prize_claim` | Main prize claims (V3 may mint multiple sequential NFTs) | `round_num`, `winner_aid`, `amount`, `token_id`, `num_cs_nfts` |
| `cg_prize` | Unified prize records | `round_num`, `winner_index`, `ptype` |
| `cg_raffle_nft_prize` | Raffle NFT prizes | `round_num`, `winner_aid`, `token_id`, `winner_idx` |
| `cg_raffle_eth_prize` | Raffle ETH prizes | `round_num`, `winner_aid`, `amount` |
| `cg_endurance_prize` | Endurance champion prizes | `round_num`, `erc721_token_id`, `erc20_amount` |
| `cg_lastcst_prize` | Last CST bidder prizes | `round_num`, `erc721_token_id`, `erc20_amount` |
| `cg_chrono_warrior_prize` | Chrono warrior prizes | `round_num`, `eth_amount`, `cst_amount`, `nft_id` |

#### Bidding Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_bid` | Bid events | `bidder_aid`, `round_num`, `bid_type`, `eth_price`, `cst_price`, `msg` |
| `cg_bid_reward` | Normalized CST reward recipients (current/previous bidder) | `bid_id`, `recipient_aid`, `reward_type`, `amount` |
| `cg_first_bid` | First bid in each round | `round_num`, `start_ts` |
| `cg_chat_revision` | Singleton invalidation generation for the v2 chat API (see [chat-api.md](chat-api.md)); bumped by triggers on `cg_bid` edits and `cg_banned_bids` changes | `revision` |

#### Donation Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_eth_donated` | ETH donations | `donor_aid`, `round_num`, `amount` |
| `cg_eth_donated_wi` | ETH donations with info | `record_id`, `donor_aid`, `amount` |
| `cg_donation_json` | Donation metadata (JSON) | `record_id`, `data` |
| `cg_donation_received` | Charity wallet receipts | `donor_aid`, `amount` |
| `cg_donation_sent` | Charity wallet disbursements | `charity_aid`, `amount` |
| `cg_erc20_donation` | ERC20 token donations | `round_num`, `donor_aid`, `token_aid`, `amount` |
| `cg_nft_donation` | NFT donations | `round_num`, `donor_aid`, `token_aid`, `token_id` |

#### NFT & Token Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_mint_event` | NFT mint events | `owner_aid`, `token_id`, `round_num`, `seed` |
| `cg_token_name` | NFT name changes | `token_id`, `token_name` |
| `cg_erc721_transfer` | ERC721 transfers | `token_id`, `from_aid`, `to_aid`, `otype` |
| `cg_erc20_transfer` | ERC20 transfers | `value`, `from_aid`, `to_aid`, `otype` |
| `cg_costok_owner` | CosmicToken balances | `owner_aid`, `cur_balance` |
| `cg_nft_approval` | ERC721 Approval on the Cosmic Signature NFT | `owner_aid`, `approved_aid`, `token_id` |
| `cg_nft_approval_for_all` | ERC721 ApprovalForAll on the Cosmic Signature NFT | `owner_aid`, `operator_aid`, `approved` |
| `cg_token_approval` | ERC20 Approval on the CosmicToken | `owner_aid`, `spender_aid`, `value` |
| `cg_token_delegate_changed` | ERC20 Votes delegation changes | `delegator_aid`, `from_delegate_aid`, `to_delegate_aid` |
| `cg_token_delegate_votes_changed` | ERC20 Votes voting-power changes | `delegate_aid`, `previous_votes`, `new_votes` |
| `cg_eip712_domain_changed` | EIP712DomainChanged (token permit domain, DAO vote domain) | `contract_aid` |
| `cg_token_traits` | Per-seed art traits ingested from the asset host, served in ERC-721 metadata ([ADR-0011](adr/0011-nft-trait-ingestion.md)) | `seed`, `attributes`, `content_hash` |
| `cg_token_traits_fetch` | Trait-ingest bookkeeping (ETags, retry backoff, drift alarms); never gates the read path | `seed`, `next_attempt_at`, `drift_detected_at` |

#### DAO Tables (CosmicSignatureDao, OpenZeppelin Governor)

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_dao_proposal_created` | ProposalCreated with the verbatim call batch | `proposal_id`, `proposer_aid`, `targets`, `call_values`, `calldatas`, `vote_start`, `vote_end` |
| `cg_dao_proposal_state` | ProposalQueued (1) / ProposalExecuted (2) / ProposalCanceled (3) | `proposal_id`, `state`, `eta_seconds` |
| `cg_dao_vote_cast` | VoteCast and VoteCastWithParams | `voter_aid`, `proposal_id`, `support`, `weight`, `params` |
| `cg_dao_setting_changed` | ProposalThresholdSet (1), VotingDelaySet (2), VotingPeriodSet (3), QuorumNumeratorUpdated (4) | `setting`, `old_value`, `new_value` |

#### Failure Events and Error Lookup

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_fund_transf_err` | FundTransferFailed (pre-V3.1 game charity donation; CST staking wallet charity sweep) | `destination_aid`, `amount`, `err_str` |
| `cg_eth_to_charity_failed` | V3.1 EthTransferToCharityFailed | `charity_aid`, `amount` |
| `cg_arbitrum_error` | Arbitrum precompile call failures | `err_str` |
| `cg_error_lookup` | Signature (topic0 / error selector) to message for every custom error and failure event; generated by `scripts/gen-cg-error-lookup.py` | `signature`, `kind`, `name`, `err_str`, `err_strs` |

#### Staking Tables (CST)

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_nft_staked_cst` | CST NFT stake events | `staker_aid`, `token_id`, `round_num` |
| `cg_nft_unstaked_cst` | CST NFT unstake events | `staker_aid`, `token_id`, `reward` |
| `cg_staking_eth_deposit` | ETH deposits for staking rewards | `round_num`, `deposit_amount`, `amount_per_token`, `reward_per_staked_nft`, `accum_modulo` |
| `cg_st_reward` | Individual staking rewards | `staker_aid`, `token_id`, `deposit_id`, `reward` |
| `cg_staker_cst` | Staker statistics | `staker_aid`, `total_tokens_staked`, `total_reward` |
| `cg_staked_token_cst` | Currently staked tokens | `staker_aid`, `token_id`, `stake_action_id` |

#### Staking Tables (RandomWalk)

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_nft_staked_rwalk` | RWalk NFT stake events | `staker_aid`, `token_id` |
| `cg_nft_unstaked_rwalk` | RWalk NFT unstake events | `staker_aid`, `token_id`, `action_counter` |
| `cg_staker_rwalk` | RWalk staker statistics | `staker_aid`, `total_tokens_staked` |
| `cg_staked_token_rwalk` | Currently staked RWalk tokens | `staker_aid`, `token_id` |

#### Statistics Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `cg_round_stats` | Per-round statistics and V3 champion snapshots | `round_num`, `total_bids`, `total_eth_in_bids`, `endurance_champion_duration`, `chrono_warrior_duration` |
| `cg_glob_stats` | Global statistics | `num_bids`, `num_wins`, `total_raffle_eth_deposits` |
| `cg_bidder` | Bidder statistics | `bidder_aid`, `num_bids`, `max_bid` |
| `cg_winner` | Winner statistics | `winner_aid`, `prizes_count`, `prizes_sum` |
| `cg_donor` | Donor statistics | `donor_aid`, `count_donations`, `total_eth_donated` |

#### Admin/Configuration Tables

Tables prefixed with `cg_adm_*` track configuration changes:
- `cg_adm_charity_pcent`, `cg_adm_main_prize_pcent`, `cg_adm_stake_pcent`
- `cg_adm_raffle_pcent`, `cg_adm_chrono_pcent`
- `cg_adm_charity_wallet`, `cg_adm_rwalk_addr`, `cg_adm_prizes_wallet_addr`
- `cg_adm_time_inc`, `cg_adm_price_inc`, `cg_adm_acttime`
- V3 late-bid divisor/premium, last-bidder reward percentage and main-prize
  NFT-count tables; V3.1 CST bid price decline multiplier
  (`cg_adm_cst_price_decline_mul`, `cg_adm_cst_price_decline_mul_div`) and
  `cg_adm_eth_bid_refund_gas_limit`. Event-less V3 observations are stored separately in
  `cg_live_state_updates`; startup contract sync only reports drift and never
  fabricates `evt_log` rows.

#### Art Auction Tables (V4)

Migration 00040 adds one table per V4 art-auction event — the game proxy's
wiring events (`cg_art_auction_configured`, `cg_adm_art_auction_opening_bid`,
`cg_art_auction_nfts_minted`, `cg_chaos_zero_cycle_funded`) and the full
event set of the non-upgradeable `CosmicSignatureArtAuction` contract
(`cg_art_auction_batch`, `cg_art_auction_bid`,
`cg_art_auction_refund_credited`, `cg_art_auction_refund_withdrawn`,
`cg_art_auction_settled`, `cg_art_auction_nft_delivered`,
`cg_art_auction_proceeds`, `cg_art_auction_surplus`). No trigger-maintained
aggregates by design. See [art-auction.md](art-auction.md) for the module's
full event→table mapping, the dynamic contract watching and the validator
coverage.

### 3. RandomWalk Schema

RandomWalk NFT/ranking tables plus the shared marketplace event ledger.
Marketplace rows carry the traded collection address, so both RandomWalk and
Cosmic Signature expose collection-scoped views without cross-collection
leakage.

#### Core Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `rw_token` | Token information | `token_id`, `cur_owner_aid`, `seed_hex`, `last_price` |
| `rw_new_offer` | Marketplace offers | `offer_id`, `token_id`, `seller_aid`, `buyer_aid`, `price`, `active` |
| `rw_item_bought` | Purchase events | `offer_id`, `seller_aid`, `buyer_aid` |
| `rw_offer_canceled` | Cancelled offers | `offer_id` |
| `rw_withdrawal` | Withdrawal events | `token_id`, `aid`, `amount` |
| `rw_token_name` | Token name changes | `token_id`, `new_name` |
| `rw_mint_evt` | Mint events | `token_id`, `owner_aid`, `seed`, `price` |
| `rw_transfer` | Token transfers | `token_id`, `from_aid`, `to_aid`, `otype` |

#### Statistics Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `rw_stats` | Per-contract statistics | `rwalk_aid`, `total_vol`, `total_num_trades` |
| `rw_mkt_stats` | Marketplace statistics | `contract_aid`, `total_vol`, `total_buy_orders` |
| `rw_user_stats` | User statistics | `user_aid`, `total_vol`, `total_profit` |
| `rw_uranks` | User rankings | `aid`, `top_profit`, `top_trades`, `top_volume` |

### 4. ChaosZero Schema

Migration 00039 adds the `cz_*` tables: the one-row contract registry
(`cz_contracts`) and ETL watermark (`cz_proc_status`), one table per
`IndependentOutcomeMarket` event (`cz_round_initialized`, `cz_round_funded`,
`cz_trade`, `cz_position_split`, `cz_positions_merged`, `cz_round_settled`,
`cz_claim`, `cz_answers_observed`), the `OutcomeSettlementVault` events
(`cz_cycle_escrowed`, `cz_paid`) and the inherited ERC-1155 events
(`cz_position_transfer`, `cz_approval_for_all`). No trigger-maintained
aggregates by design. See [chaoszero.md](chaoszero.md) for the full
event→table mapping and the market mechanics.

### Key Relationships

```
evt_log (raw events)
    │
    ├──▶ cg_bid, cg_prize_claim, cg_mint_event, ... (CosmicGame events)
    │
    ├──▶ rw_new_offer, rw_mint_evt, rw_transfer, ... (RandomWalk events)
    │
    └──▶ cz_trade, cz_round_settled, cz_claim, ... (ChaosZero events)

address (address registry)
    │
    └──▶ *_aid foreign keys in all tables
```

---

## ETL Process

The ETL (Extract, Transform, Load) process synchronizes blockchain events to the database.

### Processing Flow

```
┌──────────────────────────────────────────────────────────────────┐
│                        ETL Main Loop                              │
├──────────────────────────────────────────────────────────────────┤
│  1. Get last processed block (cg_/rw_/cz_proc_status watermark)   │
│  2. Fetch current block number from blockchain                    │
│  3. Calculate block range (adaptive batch sizing: 1K-1M blocks)   │
│  4. Fetch events using eth_getLogs (FilterLogs)                   │
│  5. For each block with events — in ONE database transaction      │
│     (ADR-0010): for each of its events:                           │
│     a. Ensure block exists in database                            │
│     b. Ensure transaction exists in database                      │
│     c. Insert raw event log (RLP-encoded)                         │
│     d. Decode and process event (domain-specific)                 │
│     then update the processing status and COMMIT — the block's    │
│     rows, domain writes and watermark land (or vanish) together   │
│  6. Acknowledge the event-free tail of the scanned range          │
│  7. Repeat                                                        │
└──────────────────────────────────────────────────────────────────┘
```

### Event Fetching

**Location**: `internal/indexer/run.go` (fetch loop), `internal/indexer/boundedclient.go` (bounded `FilterLogs` wrapper), `internal/indexer/policy.go` (adaptive batch sizing)

- Uses `ethclient.FilterLogs()` to fetch events
- Filters by contract addresses and block ranges
- Adaptive batch sizing based on event density

### Raw Event Storage

**Location**: `internal/store/blockchain_insert.go` (`InsertEventLog`)

Events are first stored in raw form:

1. Extract `topic0_sig` (first 4 bytes of `Topics[0]`)
2. RLP-encode the log
3. Look up/create contract address ID
4. Insert into `evt_log` table

```sql
INSERT INTO evt_log (block_num, tx_id, contract_aid, topic0_sig, log_index, log_rlp)
VALUES ($1, $2, $3, $4, $5, $6)
```

### Event Processing

**Location**:
- `internal/indexer/handler.go` → `LogProcessor` + `Registry.ProcessLog` (shared dispatch)
- `internal/indexer/cosmicgame/` → CosmicGame decode/store handler pairs
- `internal/indexer/randomwalk/` → RandomWalk decode/store handler pairs

Process flow:
1. Retrieve event log from `evt_log` by ID (`LogProcessor`)
2. RLP-decode back to `types.Log`
3. Match event signature (`Topics[0]`) and emitting contract to the registered handlers
4. `Decode` step: decode event data using the contract ABI, extract indexed parameters from `Topics[]` (pure — fuzzed per package)
5. `Store` step: enrichment queries/contract reads, then insert into the domain-specific table

### Running the ETL

```bash
# Build (from the repo root)
make cg-etl rw-etl

# Run (requires environment variables)
./bin/cg-etl
./bin/rw-etl
```

Required environment variables:
- `PGSQL_USERNAME`, `PGSQL_PASSWORD`, `PGSQL_DATABASE`, `PGSQL_HOST`
- `RPC_URL` (Ethereum RPC endpoint)

---

## Contract Event Mapping

This section describes how Solidity contract events map to database tables.

### Event Identification

Events are identified by the first 4 bytes of `keccak256(event_signature)`.

### CosmicGame Event Mappings

| Solidity Event | Database Table | Description |
|----------------|----------------|-------------|
| `BidPlaced(uint256 indexed roundNum, address indexed bidder, int256 indexed randomWalkTokenId, ...)` | `cg_bid` | User placed a bid |
| `MainPrizeClaimed(uint256 indexed roundNum, address indexed winner, ...)` | `cg_prize_claim` | Main prize claimed |
| `EthDonated(address indexed donor, uint256 indexed roundNum, uint256 amount)` | `cg_eth_donated` | ETH donated |
| `EthDonatedWithInfo(address indexed donor, uint256 indexed roundNum, uint256 recordId, uint256 amount)` | `cg_eth_donated_wi` | ETH donated with metadata |
| `NftMinted(address indexed owner, uint256 tokenId, uint256 roundNum, bytes32 seed)` | `cg_mint_event` | CosmicSignature NFT minted |
| `RaffleWinnerPrizePaid(uint256 indexed roundNum, address indexed winner, uint256 tokenId, ...)` | `cg_raffle_nft_prize` | Raffle NFT prize awarded |
| `RaffleWinnerBidderEthPrizeAllocated(uint256 indexed roundNum, address indexed winner, uint256 amount)` | `cg_raffle_eth_prize` | Raffle ETH prize awarded |
| `EnduranceChampionPrizePaid(uint256 indexed roundNum, address indexed winner, ...)` | `cg_endurance_prize` | Endurance champion prize |
| `LastCstBidderPrizePaid(uint256 indexed roundNum, address indexed winner, ...)` | `cg_lastcst_prize` | Last CST bidder prize |
| `ChronoWarriorPrizePaid(uint256 indexed roundNum, address indexed winner, ...)` | `cg_chrono_warrior_prize` | Chrono warrior prize |
| `NftStaked(uint256 indexed actionId, address indexed staker, uint256 tokenId, ...)` | `cg_nft_staked_cst` | CST NFT staked |
| `NftUnstaked(uint256 indexed actionId, address indexed staker, uint256 tokenId, ...)` | `cg_nft_unstaked_cst` | CST NFT unstaked |
| `EthDepositReceived(uint256 indexed roundNum, uint256 depositId, ...)` | `cg_staking_eth_deposit` | ETH deposited for staking rewards |
| `Transfer(address from, address to, uint256 tokenId)` | `cg_erc721_transfer` | ERC721 token transfer |
| `Transfer(address from, address to, uint256 value)` | `cg_erc20_transfer` | ERC20 token transfer |
| `FundTransferFailed(string errStr, address indexed destinationAddress, uint256 amount)` | `cg_fund_transf_err` | Rejected ETH send (pre-V3.1 game charity donation; CST staking wallet `tryPerformMaintenance`) |
| `Approval` / `ApprovalForAll` (CosmicSignatureNft) | `cg_nft_approval`, `cg_nft_approval_for_all` | ERC721 approvals |
| `Approval` / `DelegateChanged` / `DelegateVotesChanged` / `EIP712DomainChanged` (CosmicSignatureToken) | `cg_token_approval`, `cg_token_delegate_changed`, `cg_token_delegate_votes_changed`, `cg_eip712_domain_changed` | ERC20 allowance, Votes delegation, permit domain |
| `ProposalCreated` / `ProposalQueued` / `ProposalExecuted` / `ProposalCanceled` / `VoteCast` / `VoteCastWithParams` / `ProposalThresholdSet` / `VotingDelaySet` / `VotingPeriodSet` / `QuorumNumeratorUpdated` / `EIP712DomainChanged` (CosmicSignatureDao) | `cg_dao_proposal_created`, `cg_dao_proposal_state`, `cg_dao_vote_cast`, `cg_dao_setting_changed`, `cg_eip712_domain_changed` | Governor lifecycle, votes and settings |

The V4 art-auction module adds twelve more events (four emitted by the game
proxy, eight by the `CosmicSignatureArtAuction` contract), each stored in its
own `cg_art_auction_*` / `cg_chaos_zero_cycle_funded` table — the complete
mapping is in [art-auction.md](art-auction.md). The ChaosZero market and
vault events map one-to-one onto the `cz_*` tables the same way — see
[chaoszero.md](chaoszero.md).

Every event declared in the ABI of every deployed contract has a handler
admitting that contract; `TestEveryABIEventHasHandler` (the cosmicgame and
randomwalk indexer packages) fails the build when a regenerated ABI adds
one, and the ChaosZero registry is pinned the same way by
`TestRegistryConstantsMatchABIEventIDs`.

### RandomWalk Event Mappings

| Solidity Event | Database Table | Description |
|----------------|----------------|-------------|
| `NewOffer(uint256 indexed offerId, uint256 indexed tokenId, address seller, ...)` | `rw_new_offer` | New marketplace offer |
| `ItemBought(uint256 indexed offerId, address indexed seller, address indexed buyer)` | `rw_item_bought` | Offer accepted |
| `OfferCanceled(uint256 indexed offerId)` | `rw_offer_canceled` | Offer cancelled |
| `WithdrawalEvent(uint256 indexed tokenId, address indexed to, uint256 amount)` | `rw_withdrawal` | Funds withdrawn |
| `TokenNameEvent(uint256 indexed tokenId, string newName)` | `rw_token_name` | Token renamed |
| `MintEvent(uint256 indexed tokenId, address indexed owner, bytes32 seed, uint256 price)` | `rw_mint_evt` | Token minted |
| `Transfer(address from, address to, uint256 tokenId)` | `rw_transfer` | Token transferred |
| `Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)` | `rw_approval` | ERC721 approval |
| `ApprovalForAll(address indexed owner, address indexed operator, bool approved)` | `rw_approval_for_all` | ERC721 operator approval |
| `OwnershipTransferred(address indexed previousOwner, address indexed newOwner)` | `rw_ownership_transferred` | Contract owner changed |

### Event Decoding Example

```go
// BidPlaced decode step (internal/indexer/cosmicgame/handlers_bidding.go)
func (h *Handlers) decodeBidPlacedV1(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGBidEvent, error) {
    // 1. Decode non-indexed data using the generated binding
    var ethEvt cgc.CosmicSignatureGameBidPlaced
    if err := h.gameABI.UnpackIntoInterface(&ethEvt, "BidPlaced", lg.Data); err != nil {
        return nil, err
    }

    // 2. Extract indexed parameters from Topics
    evt := &cgmodel.CGBidEvent{}
    evt.RoundNum = lg.Topics[1].Big().Int64()
    evt.LastBidderAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
    evt.RandomWalkTokenId = lg.Topics[3].Big().Int64()
    evt.EthPrice = ethEvt.PaidEthPrice.String()
    // ... bid type, CST price, prize time, message ...
    return evt, nil
}
```

The paired `Store` step inserts the decoded record into `cg_bid`.

### Address Normalization

All Ethereum addresses are normalized to address IDs:

```go
// (*store.Store).LookupOrCreateAddress — internal/store/address.go
aid, err := s.LookupOrCreateAddress(ctx, addr, blockNum, txID)  // Returns BIGINT address_id
```

This reduces storage and enables efficient joins.

---

## API Layer

The web server provides a REST API for accessing data.

### Server Architecture

**Location**: `cmd/apiserver/` (handlers in `internal/api/`)

- Framework: stdlib net/http (Go 1.22+ ServeMux) via the thin `internal/api/httpx` toolkit; route table assembled in `internal/api/routes`
- Database: PostgreSQL via the pgx-native `internal/store` layer
- Response format: JSON

### Database Connection

```go
// Environment variables (PGSQL_ prefix only)
PGSQL_USERNAME, PGSQL_PASSWORD, PGSQL_DATABASE, PGSQL_HOST
```

### Response Format

```json
{
  "status": 1,      // 1 = success, 0 = error
  "error": "",      // Error message if status = 0
  // ... data fields
}
```

### API Endpoints

#### Statistics & Dashboard

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/statistics/dashboard` | Dashboard statistics |
| `GET /api/cosmicgame/statistics/counters` | Record counters |
| `GET /api/cosmicgame/statistics/unique/bidders` | Unique bidder count |
| `GET /api/cosmicgame/statistics/unique/winners` | Unique winner count |
| `GET /api/cosmicgame/statistics/unique/donors` | Unique donor count |

#### Rounds

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/rounds/list/:offset/:limit` | List prize rounds |
| `GET /api/cosmicgame/rounds/info/:prize_num` | Round details |
| `GET /api/cosmicgame/rounds/current/time` | Current round prize time |

#### Bids

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/bid/list/all/:offset/:limit` | All bids |
| `GET /api/cosmicgame/bid/info/:evtlog_id` | Bid details |
| `GET /api/cosmicgame/bid/list/by_round/:round_num/:sort/:offset/:limit` | Bids by round |
| `GET /api/cosmicgame/bid/cst_price` | Current CST bid price |
| `GET /api/cosmicgame/bid/eth_price` | Current ETH bid price |

#### Prizes

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/prizes/history/global/:offset/:limit` | Global prize history |
| `GET /api/cosmicgame/prizes/history/by_user/:user_addr/:offset/:limit` | User prize history |
| `GET /api/cosmicgame/prizes/eth/raffle/global` | Raffle ETH deposits |
| `GET /api/cosmicgame/prizes/eth/unclaimed/by_user/:user_addr/:offset/:limit` | User's unclaimed prizes |

#### User

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/user/info/:user_addr` | User information |
| `GET /api/cosmicgame/user/balances/:user_addr` | User balances |
| `GET /api/cosmicgame/user/notif_red_box/:user_addr` | User notifications |

#### CosmicSignature (CST) NFTs

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/cst/list/all/:offset/:limit` | All CST tokens |
| `GET /api/cosmicgame/cst/list/by_user/:user_addr/:offset/:limit` | User's CST tokens |
| `GET /api/cosmicgame/cst/info/:token_id` | Token details |
| `GET /api/cosmicgame/cst/transfers/all/:token_id/:offset/:limit` | Token transfer history |

#### Cosmic Token (CT - ERC20)

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/ct/balances` | All CT balances |
| `GET /api/cosmicgame/ct/statistics` | CT statistics |
| `GET /api/cosmicgame/ct/summary/by_user/:user_addr` | User's CT summary |

#### Donations

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/donations/eth/simple/list/:offset/:limit` | ETH donations |
| `GET /api/cosmicgame/donations/nft/list/:offset/:limit` | NFT donations |
| `GET /api/cosmicgame/donations/erc20/global/:offset/:limit` | ERC20 donations |
| `GET /api/cosmicgame/donations/charity/deposits` | Charity deposits |

#### Staking

| Endpoint | Description |
|----------|-------------|
| `GET /api/cosmicgame/staking/cst/staked_tokens/all` | All staked CST tokens |
| `GET /api/cosmicgame/staking/cst/staked_tokens/by_user/:user_addr` | User's staked tokens |
| `GET /api/cosmicgame/staking/cst/rewards/global` | Global staking rewards |
| `GET /api/cosmicgame/staking/cst/rewards/to_claim/by_user/:user_addr` | User's claimable rewards |
| `GET /api/cosmicgame/staking/rwalk/staked_tokens/all` | All staked RWalk tokens |

#### Art Auction (V4)

16 routes under `/api/cosmicgame/art_auction/`: paginated lists over every
auction event table plus the derived `lot/info/:nft_id`,
`user/info/:user_addr` and `bid/info/:evtlog_id` summaries. Added after the
v1 freeze, so (like ChaosZero) they are exempt from the v1 deprecation
headers. Full inventory in [openapi.yaml](openapi.yaml) and
[art-auction.md](art-auction.md).

#### RandomWalk API

| Endpoint | Description |
|----------|-------------|
| `GET /api/randomwalk/tokens/list/sequential` | Token list |
| `GET /api/randomwalk/tokens/info/:token_id` | Token info |
| `GET /api/randomwalk/current_offers/:order_by` | Current offers |
| `GET /api/randomwalk/floor_price` | Floor price |
| `GET /api/randomwalk/trading/history/:offset/:limit` | Trading history |
| `GET /api/randomwalk/statistics/by_token` | Token statistics |
| `GET /api/randomwalk/user/info/:user_aid` | User information |

#### ChaosZero API

20 routes under `/api/chaoszero/`: the contract registry and global
statistics, rounds (list and per-round detail with question odds), trades
(global, by round, by user), the profit-ranked traders list, and paginated
lists over the remaining event tables (funding, splits, merges, settlements,
claims, answers, escrows, payouts, position transfers, approvals). Added
after the v1 freeze and entirely outside the deprecated v1 surface. Full
inventory in [openapi.yaml](openapi.yaml) and [chaoszero.md](chaoszero.md).

### Running the Web Server

```bash
# Build (from the repo root)
make apiserver

# Run
./bin/apiserver
```

Required environment variables:
- `DATABASE_URL` (or the individual `PGSQL_USERNAME`, `PGSQL_PASSWORD`,
  `PGSQL_DATABASE`, `PGSQL_HOST`)
- `RPC_URL` (for live blockchain queries)
- `ENABLE_ROUTES_COSMICGAME` / `ENABLE_ROUTES_RANDOMWALK` (optional, default true)

The canonical, resource-oriented v2 surface is documented in
[openapi-v2.yaml](openapi-v2.yaml) and [ADR-0005](adr/0005-api-v2.md); its
endpoint inventory is complete and [api-v2-migration.md](api-v2-migration.md)
maps every v1 path to its replacement. The frozen v1 reference is
[openapi.yaml](openapi.yaml) — deprecated (every v1 response carries RFC 9745
`Deprecation` headers) but answering byte-identically until the ADR-0005
sunset gates are met. The full environment-variable reference is
[.env.example](../.env.example).

---

## Directory Structure

```
.
├── contracts/              # Generated abigen contract bindings
│   ├── cosmicgame/
│   ├── randomwalk/
│   └── chaoszero/
├── internal/store/         # Database layer
│   ├── db.go               # Connection management
│   ├── blockchain_insert.go # Raw event insertion
│   ├── cosmicgame/         # CosmicGame queries
│   ├── randomwalk/         # RandomWalk queries
│   └── chaoszero/          # ChaosZero queries
├── internal/indexer/       # Shared indexing engine (polling loop, block ops, retries, metrics, handler registry)
│   ├── cosmicgame/         # CosmicGame event handlers (decode/store pairs) + startup contract sync
│   ├── randomwalk/         # RandomWalk event handlers (decode/store pairs)
│   └── chaoszero/          # ChaosZero event handlers (decode/store pairs)
├── cmd/cg-etl/             # CosmicGame indexer binary (pure wiring)
├── cmd/rw-etl/             # RandomWalk indexer binary (pure wiring)
├── cmd/cz-etl/             # ChaosZero indexer binary (pure wiring)
├── db/migrations/          # goose schema migrations
└── cmd/apiserver/          # Web API server
    └── (handlers in internal/api/)
```

See [architecture.md](architecture.md) for the full repository layout.

---

## Configuration

### Environment Variables

Every service loads a typed, validated configuration struct from the
environment at startup (`internal/config`); a misconfigured deployment fails
fast with every problem listed at once, and the effective configuration is
logged with secrets redacted. The complete reference is
[.env.example](../.env.example), which a test verifies against the code.
The essentials:

| Variable | Description | Required |
|----------|-------------|----------|
| `DATABASE_URL` | PostgreSQL connection URL (wins over `PGSQL_*`) | One of URL / `PGSQL_*` |
| `PGSQL_USERNAME` / `PGSQL_PASSWORD` / `PGSQL_DATABASE` / `PGSQL_HOST` | Individual PostgreSQL settings | One of URL / `PGSQL_*` |
| `RPC_URL` | Ethereum RPC endpoint | Yes |
| `ENABLE_ROUTES_COSMICGAME` | Enable CosmicGame API | No (default: true) |
| `ENABLE_ROUTES_FAQ` | Enable the FAQ proxy routes | No (default: true) |
| `LOG_FORMAT` / `LOG_LEVEL` | stdout log format (`text`/`json`) and level | No (default: `text`/`info`) |

### Database Initialization

The schema is managed by goose migrations in `db/migrations/`:

```bash
GOOSE_DBSTRING="postgres://user:pass@host:5432/db" make migrate-up
```

See [operations.md](operations.md) for adopting migrations on an existing
production database.

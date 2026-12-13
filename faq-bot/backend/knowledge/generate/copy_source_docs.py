"""Copy and normalize existing markdown documentation."""
from __future__ import annotations

from pathlib import Path

from knowledge.config import (
    CURSOR_VREF_PATH,
    DOCS_BEGINNER_DIR,
    DOCS_EXPERT_DIR,
    DOCS_SOURCES_DIR,
    REPO_NAMES,
)
from knowledge.generate.utils import read_text, relative, write_text
from knowledge.roles import FINALIZATION, OTHER_ALLOCATIONS, PARTICIPATION_CST, SIGNER_ROLES


SOURCE_MANIFEST = [
    # cursor-vref local docs (high value)
    (CURSOR_VREF_PATH / "README.md", "cursor-vref/README.md"),
    (CURSOR_VREF_PATH / "rwcg/README.md", "cursor-vref/rwcg/README.md"),
    (CURSOR_VREF_PATH / "rwcg/docs/BACKEND.md", "cursor-vref/rwcg/docs/BACKEND.md"),
    (CURSOR_VREF_PATH / "docs/BIDDING_FLOW_AUDIT.md", "cursor-vref/docs/BIDDING_FLOW_AUDIT.md"),
    (CURSOR_VREF_PATH / "docs/CLAIM_MAIN_PRIZE_AUDIT.md", "cursor-vref/docs/CLAIM_MAIN_PRIZE_AUDIT.md"),
    # smart contracts
    (REPO_NAMES["smart_contracts"] / "README.md", "smart_contracts/README.md"),
    (REPO_NAMES["smart_contracts"] / "docs/cosmic-signature-game-prizes.md", "smart_contracts/docs/cosmic-signature-game-prizes.md"),
    (REPO_NAMES["smart_contracts"] / "docs/cosmic-signature-contracts-functional-requirements.md", "smart_contracts/docs/cosmic-signature-contracts-functional-requirements.md"),
    (REPO_NAMES["smart_contracts"] / "docs/QUICKSTART.md", "smart_contracts/docs/QUICKSTART.md"),
    (REPO_NAMES["smart_contracts"] / "tasks/docs/Cosmic-Signature-Contracts-Deployment-And-Registration.md", "smart_contracts/tasks/docs/deployment-and-registration.md"),
    # backend
    (REPO_NAMES["backend_api"] / "rwcg/docs/BACKEND.md", "backend_api/rwcg/docs/BACKEND.md"),
    (REPO_NAMES["backend_api"] / "rwcg/README.md", "backend_api/rwcg/README.md"),
    # frontend
    (REPO_NAMES["frontend"] / "README.md", "frontend/README.md"),
    (REPO_NAMES["frontend"] / "QUICK_START.md", "frontend/QUICK_START.md"),
]


def run() -> None:
    copied = []
    missing = []
    for src, dest_name in SOURCE_MANIFEST:
        dest = DOCS_SOURCES_DIR / dest_name
        if not src.exists():
            missing.append(str(src))
            continue
        content = read_text(src)
        header = f"<!-- source: {relative(src, src.anchor)} -->\n\n" if False else f"<!-- source: {src} -->\n\n"
        write_text(dest, header + content)
        copied.append({"source": str(src), "dest": dest_name})

    write_text(
        DOCS_SOURCES_DIR / "_manifest.txt",
        "\n".join(f"{item['dest']} <= {item['source']}" for item in copied)
        + ("\n\nMissing:\n" + "\n".join(missing) if missing else ""),
    )


def generate_beginner_overview() -> None:
    overview = f"""# Cosmic Signature — Project Overview (Beginner)

Cosmic Signature is a procedural on-chain art protocol on Arbitrum One.

{SIGNER_ROLES}

{FINALIZATION}

## What you need
- A Web3 wallet connected to Arbitrum One.
- ETH for gas and enough ETH or CST for the Gesture Cost.
- The first Gesture in every Cycle uses ETH. An eligible Random Walk NFT can reduce the ETH cost.

## Explore
1. Make a Gesture on the [Observatory](https://app.cosmicsignature.com/).
2. Read [How it works](https://app.cosmicsignature.com/how-it-works) and review the [current Cycle](https://app.cosmicsignature.com/current-cycle).
3. Browse Cosmic Signature NFTs in the [gallery](https://app.cosmicsignature.com/gallery).
4. Review [allocations](https://app.cosmicsignature.com/allocation) and [anchoring](https://app.cosmicsignature.com/anchoring).

## Tokens
CST is the Cosmic Signature Token, an ERC-20 token. The protocol uses it for CST Gestures,
Participation CST and Recognition CST. Gas fees always use ETH.

## Sources
- Production contracts in `contracts/production/`, including `BiddingV3.sol` and `MainPrizeV2Base.sol`
- [Contract addresses](https://app.cosmicsignature.com/contracts)
- Gestures in `02-how-to-bid.md`, allocations in `03-prizes-and-winning.md`, wallet setup in `04-wallet-and-network.md`
"""
    write_text(DOCS_BEGINNER_DIR / "00-project-overview.md", overview)


def generate_beginner_bidding_doc() -> None:
    bidding = f"""# How to Make a Gesture (Beginner)

1. Open the [Observatory](https://app.cosmicsignature.com/) and connect a wallet on Arbitrum One.
2. Review the current Gesture Cost and set aside ETH for gas.
3. Use ETH for the opening Gesture. Later Gestures can use ETH or CST.
4. Optionally use an eligible Random Walk NFT for an ETH discount, add a message or attach assets.
5. Confirm the transaction in your wallet and wait for on-chain confirmation.

## What happens next
{SIGNER_ROLES}

The first Gesture starts the countdown. Each later Gesture adds time to the stored deadline.
{FINALIZATION}

{PARTICIPATION_CST}

## Troubleshooting
- **Insufficient funds** — check your ETH for gas and the current ETH or CST cost.
- **Wrong network** — switch your wallet to Arbitrum One.
- **Cycle inactive** — wait until the Cycle opens.
- **Transaction reverted** — check the cost, timing and any approvals for attached assets.
  Attachments require approval for the Allocations Wallet (`PrizesWallet`).

## Sources
- `contracts/production/BiddingV3.sol` and `contracts/production/BiddingV2Base.sol`
- `contracts/production/MainPrizeCommonV2.sol` and `contracts/production/MainPrizeV2Base.sol`
"""
    write_text(DOCS_BEGINNER_DIR / "02-how-to-bid.md", bidding)


def generate_beginner_prizes_doc() -> None:
    prizes = f"""# Cycle Allocations (Beginner)

## Who can finalize?
{SIGNER_ROLES}

{FINALIZATION}

The Signature Allocation includes ETH, Recognition CST, Cosmic Signature NFTs and
priority to retrieve attached tokens and NFTs from the Allocations Wallet.

## Other allocations
{OTHER_ALLOCATIONS}

{PARTICIPATION_CST}

## Retrieval
Finalize on the [Observatory](https://app.cosmicsignature.com/). Retrieve secondary ETH
and attached assets separately from the Allocations Wallet before the retrieval deadline.

## Sources
- [Current Cycle](https://app.cosmicsignature.com/current-cycle)
- `contracts/production/MainPrizeV2Base.sol`, `MainPrizeV3.sol`, `BiddingV3.sol` and `PrizesWallet.sol`
- `smart_contracts/docs/cosmic-signature-game-prizes.md` and `cursor-vref/docs/CLAIM_MAIN_PRIZE_AUDIT.md`
"""
    write_text(DOCS_BEGINNER_DIR / "03-prizes-and-winning.md", prizes)


def generate_beginner_wallet_doc() -> None:
    wallet = """# Wallet and Network Setup (Beginner)

## Supported wallet
MetaMask or any injected EIP-1193 wallet supported by the site.

## Steps
1. Install MetaMask from https://metamask.io
2. Create or import a wallet
3. Add Arbitrum network if not present (the site may prompt you to switch)
4. Fund the wallet with ETH on Arbitrum
5. Connect on the website via **Connect Wallet**

## Contract addresses
The frontend loads live contract addresses from the backend dashboard API (`ContractAddrs`).
Visit **`/contracts`** to inspect addresses for the current deployment.

## Security tips
- Never share your seed phrase
- Verify you are on the official website
- Review transaction details before signing
"""
    write_text(DOCS_BEGINNER_DIR / "04-wallet-and-network.md", wallet)


def generate_expert_architecture_doc() -> None:
    arch = """# System Architecture (Expert)

## Components
1. **Smart contracts** — Cosmic Signature production contracts on Arbitrum
2. **Backend (`rwcg`)** — Go API + PostgreSQL + ETL indexers
3. **Frontend** — Next.js app consuming backend APIs and wallets for on-chain txs

## Data flow
- Participants make Gestures **directly on-chain** via the protocol contract
- Backend ETL indexes chain events into PostgreSQL
- Frontend reads Cycle state, Gesture Costs, and addresses from backend REST APIs
- Contract addresses are exposed via dashboard `ContractAddrs`

## Repositories
- Smart contracts: PredictionExplorer/Cosmic-Signature
- Backend: PredictionExplorer/augur-explorer (`rwcg/`)
- Frontend: PredictionExplorer/cosmic-front-alternate

## Key backend areas
- `rwcg/websrv/api/cosmicgame/` — REST handlers
- `rwcg/dbs/cosmicgame/` — DB access
- `rwcg/etl/cosmicgame/` — chain event ingestion
- `rwcg/contracts/cosmicgame/` — Go contract bindings

## Local monorepo note
Some operational audit docs live in `cursor-vref/docs/` and may be ahead of the public GitHub mirrors.
"""
    write_text(DOCS_EXPERT_DIR / "00-architecture.md", arch)


def generate_expert_deployment_doc() -> None:
    deployment = """# Deployment and Networks (Expert)

## Supported networks
- Hardhat local
- Arbitrum Sepolia (testnet)
- Arbitrum One (mainnet)

## Deployment process
1. Configure `tasks/config/deploy-cosmic-signature-contracts-config-<network>.json`
2. Set Hardhat vars for private key and Etherscan/Arbiscan API key (live networks)
3. Run `tasks/runners/run-deploy-cosmic-signature-contracts-<network>.bash`
4. Read `tasks/output/deploy-cosmic-signature-contracts-report-<network>.json`
5. Register/verify on Arbiscan for testnet/mainnet

## Instantiated contract roles
See generated facts file `deployed-contract-roles.json` for the 10 logical roles
(game, token, NFTs, wallets, DAO) expected per deployment.

## Live addresses in production UI
Frontend resolves addresses from backend dashboard statistics, not from static frontend env vars.

## OpenZeppelin upgrades
Preserve `.openzeppelin/` deployment metadata when upgrading proxied contracts.
"""
    write_text(DOCS_EXPERT_DIR / "02-deployment-and-networks.md", deployment)

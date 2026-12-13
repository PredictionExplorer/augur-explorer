"""
Smart Code Understander
Parses frontend TSX/JSX files to extract UI elements, routes, and user interactions
Then generates user-friendly answers without needing an LLM
"""
import re
import logging
from typing import List, Dict, Any, Optional
from haystack import Document

from knowledge.roles import FINALIZATION, OTHER_ALLOCATIONS, PARTICIPATION_CST, SIGNER_ROLES
from live.detector import normalize_question

logger = logging.getLogger(__name__)


class CodeUnderstander:
    """
    Understands code structure and generates user-friendly step-by-step answers
    by parsing frontend pages, extracting UI elements, and building instructions.
    Works without any LLM API key.
    """

    def __init__(self):
        self.page_route_map = {
            "game/play": {
                "name": "Observatory",
                "url": "/game/play",
                "description": "Make a Gesture and view the Last Signer",
            },
            "game/prizes": {
                "name": "Allocations",
                "url": "/game/prizes",
                "description": "Shows allocation tracks and recipients",
            },
            "game/leaderboard": {
                "name": "Leaderboard Page",
                "url": "/game/leaderboard",
                "description": "Shows participants and rankings",
            },
            "game/history": {
                "name": "History Page",
                "url": "/game/history",
                "description": "Shows past Cycles and Gesture history",
            },
            "game/how-it-works": {
                "name": "How It Works Page",
                "url": "/game/how-it-works",
                "description": "Explains Gestures and Cycle finalization",
            },
            "game/statistics": {
                "name": "Statistics Page",
                "url": "/game/statistics",
                "description": "Shows Cycle statistics and analytics",
            },
            "stake": {
                "name": "Anchoring",
                "url": "/stake",
                "description": "Anchor eligible NFTs",
            },
            "account/nfts": {
                "name": "My NFTs Page",
                "url": "/account/nfts",
                "description": "View and manage your Cosmic Signature NFTs",
            },
            "account/winnings": {
                "name": "My Allocations",
                "url": "/account/winnings",
                "description": "Review and retrieve allocations",
            },
            "account/activity": {
                "name": "Activity Page",
                "url": "/account/activity",
                "description": "View your Gestures and other activity",
            },
            "account": {
                "name": "Account Page",
                "url": "/account",
                "description": "Your account overview",
            },
            "gallery": {
                "name": "Gallery Page",
                "url": "/gallery",
                "description": "Browse Cosmic Signature NFTs",
            },
            "contracts": {
                "name": "Contracts Page",
                "url": "/contracts",
                "description": "View smart contract addresses and information",
            },
        }

    def get_page_from_file(self, file_path: str) -> Optional[Dict]:
        fp = file_path.replace("\\", "/")
        for route_key, page_info in self.page_route_map.items():
            if route_key in fp:
                return page_info
        return None

    def extract_bid_info(self, content: str) -> Dict[str, Any]:
        info = {}
        bid_types = re.findall(r'"(ETH|CST)"', content)
        if bid_types:
            info["bid_types"] = list(set(bid_types))
        if "RandomWalk" in content or "useRandomWalkNft" in content:
            info["supports_nft"] = True
        if "bidMessage" in content or "BidMessage" in content:
            info["supports_message"] = True
        if "donation" in content.lower():
            info["supports_donation"] = True
        if "showAdvancedOptions" in content:
            info["has_advanced_options"] = True
        if "isConnected" in content or "useAccount" in content:
            info["requires_wallet"] = True
        if "claimPrize" in content:
            info["has_prize_claim"] = True
        return info

    def extract_prize_info(self, content: str) -> Dict[str, Any]:
        info = {"prize_types": []}
        prize_sections = re.findall(
            r'name:\s*["\']([^"\']+)["\'],\s*'
            r'(?:percentage:\s*[^,]+,\s*)?'
            r'description:\s*["\']([^"\']+)["\'],\s*'
            r'rewards:\s*\[([^\]]+)\]',
            content,
            re.DOTALL,
        )
        for name, description, rewards_str in prize_sections:
            reward_items = re.findall(r'`([^`]+)`|["\']([^"\']+)["\']', rewards_str)
            rewards = [r[0] or r[1] for r in reward_items if r[0] or r[1]]
            info["prize_types"].append(
                {"name": name, "description": description, "rewards": rewards}
            )
        return info

    def generate_user_answer(self, question: str, documents: List[Document]) -> str:
        """Generate a user-friendly answer by understanding the code"""
        question_lower = normalize_question(question)
        bid_info: Dict = {}
        prize_info: Dict = {}
        all_page_info: List = []

        for doc in documents:
            file_path = doc.meta.get("file_path", "")
            content = doc.content
            page = self.get_page_from_file(file_path)
            if page:
                entry: Dict[str, Any] = {"page": page, "file": file_path}
                if "play" in file_path:
                    bid_info = self.extract_bid_info(content)
                    entry["bid_info"] = bid_info
                elif "prizes" in file_path or "prize" in file_path:
                    prize_info = self.extract_prize_info(content)
                    entry["prize_info"] = prize_info
                all_page_info.append(entry)

        if any(kw in question_lower for kw in (
            "last signer", "last cst signer", "last bidder", "last cst bidder",
            "last gesture", "last cst gesture", "final gesture", "final cst gesture",
            "allocation", "finalize", "participation cst",
        )):
            return self._answer_prizes(prize_info)
        if any(kw in question_lower for kw in ["gesture", "bid"]):
            return self._answer_bidding(bid_info)
        elif any(kw in question_lower for kw in ["prize", "win", "reward", "distribution", "payout"]):
            return self._answer_prizes(prize_info)
        elif any(kw in question_lower for kw in ["anchor", "stake", "staking"]):
            return self._answer_staking()
        elif any(kw in question_lower for kw in ["wallet", "connect", "metamask"]):
            return self._answer_wallet()
        elif any(kw in question_lower for kw in ["contract", "smart contract", "how many contract"]):
            return self._answer_contracts(documents)
        elif any(kw in question_lower for kw in ["nft", "cosmic signature nft"]):
            return self._answer_nfts()
        elif any(kw in question_lower for kw in ["leaderboard", "ranking", "top player"]):
            return self._answer_leaderboard()
        elif any(kw in question_lower for kw in ["history", "past cycle", "previous cycle", "past round", "previous round"]):
            return self._answer_history()
        else:
            return self._answer_general(question, documents, all_page_info)

    def _answer_bidding(self, bid_info: Dict) -> str:
        lines = [
            "**How to make a Gesture**",
            "1. Open the [Observatory](https://app.cosmicsignature.com/) and connect your wallet on Arbitrum One.",
            "2. Review the Gesture Cost and keep ETH available for gas. The opening Gesture uses ETH. "
            "For later Gestures you can choose ETH or CST.",
        ]
        if bid_info.get("supports_nft"):
            lines.append("An eligible Random Walk NFT can reduce the cost of an ETH Gesture.")
        if bid_info.get("supports_message"):
            lines.append("You can add a short public message.")
        if bid_info.get("has_advanced_options"):
            lines.append("You can also attach tokens or NFTs under Advanced Options.")
        lines += [
            "3. Confirm the transaction in your wallet and wait for on-chain confirmation.",
            "",
            SIGNER_ROLES,
            "",
            "The first Gesture starts the countdown. Later Gestures add time to the stored deadline.",
            "",
            FINALIZATION,
            "",
            PARTICIPATION_CST,
        ]
        return "\n".join(lines)

    def _answer_prizes(self, prize_info: Dict) -> str:
        lines = [
            "**Cycle roles and allocations**",
            SIGNER_ROLES,
            FINALIZATION,
            PARTICIPATION_CST,
        ]
        # Only surface indexed allocation copy that uses the new role vocabulary.
        prize_types = prize_info.get("prize_types", [])
        if any("Last CST Signer" in p["name"] for p in prize_types):
            for p in prize_types:
                lines.append(f"**{p['name']}** — {p['description']}")
                lines.extend(f"- {item}" for item in p.get("rewards", []))
        else:
            lines.append(OTHER_ALLOCATIONS)
        lines.append("See [the current Cycle](https://app.cosmicsignature.com/current-cycle) for live standings and amounts.")
        return "\n\n".join(lines)

    def _answer_staking(self) -> str:
        return "\n".join([
            "**How to anchor an NFT**\n",
            "1. Open the Anchoring page and connect your wallet.",
            "2. Choose an eligible Cosmic Signature NFT or Random Walk NFT.",
            "3. Review the action and confirm it in your wallet. Each NFT can be anchored only once.",
            "Anchored Cosmic Signature NFTs share the Anchor Distribution. "
            "Anchored Random Walk NFTs participate in a separate Stellar Selection.",
        ])

    def _answer_wallet(self) -> str:
        return "\n".join([
            "**How to Connect Your Wallet**\n",
            "**Step 1 – Install a Web3 Wallet**",
            "- Download MetaMask from https://metamask.io",
            "- Create an account and save your seed phrase securely\n",
            "**Step 2 – Click Connect Wallet**",
            "- Click the **Connect Wallet** button in the top-right corner of the site\n",
            "**Step 3 – Approve the Connection**",
            "- Select your wallet type (MetaMask, WalletConnect, etc.)",
            "- Click **Approve** in the wallet popup\n",
            "**Step 4 – Done!**",
            "- Your address appears in the top-right corner",
            "- You can now make Gestures, anchor NFTs and retrieve allocations",
            "- Make sure you have ETH for Gestures and gas fees",
        ])

    def _answer_contracts(self, documents: List[Document]) -> str:
        sol_files = sorted({
            doc.meta.get("file_path", "")
            for doc in documents
            if doc.meta.get("file_path", "").endswith(".sol")
        })
        lines = ["**Smart Contracts in Cosmic Signature**\n"]
        if sol_files:
            lines.append(f"Found {len(sol_files)} Solidity contract file(s) in the indexed documents:\n")
            for f in sol_files[:15]:
                lines.append(f"- `{f}`")
            if len(sol_files) > 15:
                lines.append(f"- ... and {len(sol_files) - 15} more")
        else:
            lines += [
                "The project includes several key smart contracts:\n",
                "- **CosmicGame** – Gestures, Cycles and allocations",
                "- **CosmicToken (CST)** – ERC-20 token used for Gestures",
                "- **CosmicSignature NFT** – ERC-721 artwork imprinted for recipients",
                "- **RandomWalkNFT** – Optional ETH Gesture discount",
                "- **StakingWallet** – Manages NFT anchoring and distributions",
                "- **CharityWallet** – Holds the Public Goods allocation",
            ]
        lines.append("\n📌 View all contract addresses on the **Contracts page**: `/contracts`")
        return "\n".join(lines)

    def _answer_nfts(self) -> str:
        return "\n".join([
            "**NFTs in Cosmic Signature**\n",
            "**Cosmic Signature NFT**",
            "- Imprinted for allocation recipients at finalization",
            "- Eligible NFTs can be anchored for Anchor Distributions",
            "- Browse all NFTs in the **Gallery**: `/gallery`",
            "- View your NFTs at `/account/nfts`\n",
            "**RandomWalk NFT**",
            "- Can reduce the cost of one ETH Gesture",
            "- Each NFT can be used for this discount only once",
            "- May also be anchored for Stellar Selection\n",
            "**How to Get NFTs**",
            "- Receive the Signature Allocation or an NFT through Stellar Selection",
            "- Hold the Endurance Champion, Chrono-Warrior or Last CST Signer title at finalization",
            "- Purchase on NFT marketplaces\n",
            "📌 View your NFTs at `/account/nfts`",
        ])

    def _answer_leaderboard(self) -> str:
        return "\n".join([
            "**Leaderboard & Rankings**\n",
            "1. Go to **/game/leaderboard** to see participant rankings",
            "2. Go to **/game/statistics** for detailed analytics\n",
            "Your personal stats:",
            "- `/account/statistics` – Your Cycle statistics",
            "- `/account/activity` – Your Gesture history",
        ])

    def _answer_history(self) -> str:
        return "\n".join([
            "**Gesture history and past Cycles**\n",
            "1. Go to **/game/history/rounds** to browse past Cycles",
            "   - See each Cycle’s recipients and allocation amounts",
            "2. Choose a Cycle to see details: `/game/history/rounds/[id]`",
            "3. View individual Gesture details: `/game/history/bids/[id]`\n",
            "📌 Your personal history is at `/account/activity`",
        ])

    def _answer_general(self, question: str, documents: List[Document], all_page_info: List) -> str:
        lines = ["Based on the Cosmic Signature codebase, here's what I found:\n"]
        pages_found = [p["page"] for p in all_page_info if p.get("page")]
        if pages_found:
            lines.append("**Relevant pages:**")
            for page in pages_found[:3]:
                lines.append(f"- **{page['name']}** (`{page['url']}`) – {page['description']}")
            lines.append("")
        for doc in documents[:2]:
            repo = doc.meta.get("repository", "unknown")
            fp = doc.meta.get("file_path", "unknown")
            snippet = doc.content[:200].replace("\n", " ").strip()
            lines.append(f"**From `{repo}/{fp}`:**")
            lines.append(f"_{snippet}..._\n")
        lines += [
            "\n💡 Try asking more specifically:",
            "- \"How do I make a Gesture?\"",
            "- \"Who receives the Signature Allocation?\"",
            "- \"How do I anchor NFTs?\"",
            "- \"How many smart contracts are there?\"",
        ]
        return "\n".join(lines)

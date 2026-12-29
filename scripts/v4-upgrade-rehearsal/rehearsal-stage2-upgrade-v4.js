"use strict";

/**
 * rehearsal-stage2-upgrade-v4.js — V4-upgrade rehearsal, stage 2 (the upgrade-day dress rehearsal).
 *
 * Performs, against the chain prepared by stage 1, exactly what upgrade day will do:
 *   1. requires the current round to be inactive OR without bids (like mainnet: run it
 *      between the main-prize claim and the next round's activation); if the round is
 *      activatable-with-no-bids it defers activation to open a maintenance window;
 *   2. upgrades the game proxy to CosmicSignatureGameV4 with `call: "reinitialize"`
 *      (emits Upgraded + Initialized(4));
 *   3. deploys a fresh PrizesWalletV2 and calls setPrizesWallet
 *      (emits PrizesWalletAddressChanged — the ETL must auto-watch the new wallet);
 *   4. reactivates the round.
 *
 * Run it while the rehearsal ETL/apiserver/frontend are up, and watch how they react.
 *
 *   HARDHAT_MODE_CODE=2 ENABLE_HARDHAT_PREPROCESSOR=true ENABLE_ASSERTS=true \
 *   ENABLE_SMTCHECKER=1 TMPDIR=$HOME/.cosmic-signature-tmp \
 *   npx hardhat run scripts/rehearsal-stage2-upgrade-v4.js --network hardhat_on_localhost
 */

const nodeFs = require("node:fs");
const nodePath = require("node:path");
const hre = require("hardhat");
const { waitForTransactionReceipt } = require("../src/Helpers.js");

// Fixed owner key from src/ContractTestingHelpers.js (dev-only, funded by stage 1).
const OWNER_PRIVATE_KEY = "0x76ca1febfcbf4447a32f397ba08d768582bb8fce17cc434f8b667c2a4c81ea50";

async function main() {
	const reportFilePath_ = nodePath.join(__dirname, "rehearsal-report.json");
	const report_ = JSON.parse(nodeFs.readFileSync(reportFilePath_, "utf8"));
	const ownerSigner_ = new hre.ethers.Wallet(OWNER_PRIVATE_KEY, hre.ethers.provider);

	// The V4 ABI is no longer a V3 superset: V4 retired the lastBidderAddress
	// storage getter (replaced by the getLastBidderAddress() view), merged the
	// endurance-anchor getters into chronoStartTimeStamp(), and renamed the
	// Dutch-auction opening/ending getters. Everything this script touches
	// (roundNum, setRoundActivationTime, setPrizesWallet) kept its selector.
	const gameFactoryV4_ = await hre.ethers.getContractFactory("CosmicSignatureGameV4", ownerSigner_);
	const game_ = gameFactoryV4_.attach(report_.cosmicSignatureGameProxyAddress);

	// Step 1. Open the maintenance window (upgrade authorizer requires an inactive round).
	// This check runs PRE-upgrade, while the proxy still runs V3, whose
	// lastBidderAddress() storage getter is absent from the V4 ABI — read it
	// through a minimal V3-shaped fragment.
	const gameV3View_ = new hre.ethers.Contract(
		report_.cosmicSignatureGameProxyAddress,
		["function lastBidderAddress() view returns (address)"],
		ownerSigner_
	);
	const lastBidderAddress_ = await gameV3View_.lastBidderAddress();
	if (lastBidderAddress_ !== hre.ethers.ZeroAddress) {
		throw new Error(
			`Round ${await game_.roundNum()} has bids (last bidder ${lastBidderAddress_}). ` +
			"Claim the main prize first (frontend or `cgctl claim-prize`), then rerun this during the between-rounds window."
		);
	}
	const farFuture_ = BigInt(Math.trunc(Date.now() / 1000)) + 365n * 24n * 3600n;
	await waitForTransactionReceipt(game_.setRoundActivationTime(farFuture_));
	console.info("Maintenance window open (round activation deferred).");

	// Steps 2 + 3 replicate test/src/GameV4UpgradeTestHelpers.js `upgradeGameToV4`:
	// the proxy upgrade with `reinitialize`, then the fresh PrizesWalletV2 +
	// setPrizesWallet — the upgrade-day choreography. The only difference is that
	// the implementation change is confirmed by polling the EIP-1967 slot (on a
	// live node, an immediate read can race the just-sent upgrade transaction).
	const gameV4Proxy_ = await hre.upgrades.upgradeProxy(
		game_,
		gameFactoryV4_,
		{ kind: "uups", call: "reinitialize" }
	);
	let v4ImplementationAddress_;
	for (let attempt_ = 0; ; ++attempt_) {
		v4ImplementationAddress_ = await hre.upgrades.erc1967.getImplementationAddress(report_.cosmicSignatureGameProxyAddress);
		if (v4ImplementationAddress_ !== report_.cosmicSignatureGameV3ImplementationAddress) break;
		if (attempt_ >= 100) throw new Error("The implementation never changed; the V4 upgrade did not land.");
		await new Promise((resolve_) => setTimeout(resolve_, 200));
	}
	console.info("Upgraded to CosmicSignatureGameV4. New implementation:", v4ImplementationAddress_);

	const prizesWalletFactory_ = await hre.ethers.getContractFactory("PrizesWalletV2", ownerSigner_);
	const prizesWallet_ = await prizesWalletFactory_.deploy(report_.cosmicSignatureGameProxyAddress);
	await prizesWallet_.waitForDeployment();
	const prizesWalletV2Address_ = await prizesWallet_.getAddress();
	await waitForTransactionReceipt(gameV4Proxy_.setPrizesWallet(prizesWalletV2Address_));
	console.info("New PrizesWalletV2:", prizesWalletV2Address_);

	// With ENABLE_ASSERTS builds, the replacement wallet asserts that it handled every
	// past round; mainnet-style replacement mid-life needs the bypass until the first
	// main-prize claim it handles (Comment-202610038 in GameV4UpgradeTestHelpers).
	const firstRoundNum_ = await gameV4Proxy_.roundNum();
	if (firstRoundNum_ > 0n) {
		await waitForTransactionReceipt(prizesWallet_.connect(ownerSigner_).setBypassSomeAsserts(true));
		console.info("PrizesWalletV2 assert bypass enabled until its first main-prize claim.");
	}

	// Step 4. Reactivate the round.
	const latestBlock_ = await hre.ethers.provider.getBlock("latest");
	await waitForTransactionReceipt(
		gameV4Proxy_.setRoundActivationTime(BigInt(latestBlock_.timestamp) + 5n)
	);
	// Same live-node quirk stage 1 compensates for: eth_call/estimateGas run
	// against the latest mined block, whose timestamp is still a few seconds
	// before the activation time just set. Bump time past it and mine one
	// block, or views stay "before activation" until the next transaction —
	// and in an ENABLE_ASSERTS build getNextEthBidPrice() then reverts with
	// panic 0x1 instead of returning a price.
	await hre.ethers.provider.send("evm_increaseTime", [30]);
	await hre.ethers.provider.send("evm_mine");
	console.info("Round reactivated; the game is live on V4.");

	report_.cosmicSignatureGameV4ImplementationAddress = v4ImplementationAddress_;
	report_.prizesWalletV2Address = prizesWalletV2Address_;
	nodeFs.writeFileSync(reportFilePath_, JSON.stringify(report_, null, "\t") + "\n");
}

main().then(() => process.exit(0)).catch((error_) => { console.error(error_); process.exit(1); });

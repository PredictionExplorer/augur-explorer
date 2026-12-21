"use strict";

/**
 * rehearsal-stage1-deploy-v3.js — V4-upgrade rehearsal, stage 1.
 *
 * Deploys the full Cosmic Signature stack on an already-running Hardhat node
 * exactly the way mainnet got there: V1 from the codebase snapshot artifacts,
 * round 0 completed (bid + claim), then proxy upgrades to V2 and V3
 * (each `reinitialize`). Finishes by activating round 1 so the game is
 * immediately playable on V3 — the state mainnet will be in on upgrade day.
 *
 * Requires a FRESH Hardhat node (the fixture warps the chain clock to a fixed
 * date and refuses to run on a chain that is already past it) and a fresh
 * TMPDIR (the OpenZeppelin upgrades manifest must not describe a previous
 * deployment). `rehearsal.bash` handles both.
 *
 * Run (note the required env, same as tasks/runners/*.bash):
 *   HARDHAT_MODE_CODE=2 ENABLE_HARDHAT_PREPROCESSOR=true ENABLE_ASSERTS=true \
 *   ENABLE_SMTCHECKER=1 TMPDIR=<fresh dir> \
 *   npx hardhat run scripts/rehearsal-stage1-deploy-v3.js --network hardhat_on_localhost
 *
 * Writes the address report to scripts/rehearsal-report.json (stage 2 reads it).
 *
 * The upgrade steps replicate test/src/GameV{2,3}UpgradeTestHelpers.js, with one
 * difference: after `upgradeProxy` they POLL the EIP-1967 implementation slot until
 * it changes. On a live node over HTTP, the helper's immediate read can win the race
 * against the just-sent upgrade transaction (never happens on the in-process network).
 */

const nodeFs = require("node:fs");
const nodePath = require("node:path");
const hre = require("hardhat");

// Renamed upstream at commit 57a6f817 ("Renamed a file. Id=202612298"); support
// worktrees pinned on either side of the rename.
function requireCodebaseSnapshotHelpers() {
	for (const name_ of ["CodebaseSnapshotTestingHelpers.js", "CodebaseSnapshotTestHelpers.js"]) {
		const path_ = nodePath.join(__dirname, "..", "src", name_);
		if (nodeFs.existsSync(path_)) {
			return require(path_);
		}
	}
	throw new Error("codebase-snapshot helpers module not found under src/");
}

const {
	COSMIC_SIGNATURE_GAME_V2_SNAPSHOT_INDEX,
	COSMIC_SIGNATURE_GAME_V3_SNAPSHOT_INDEX,
	withCodebaseSnapshotArtifacts,
} = requireCodebaseSnapshotHelpers();
const { loadFixtureDeployContractsForTesting } = require("../src/ContractTestingHelpers.js");
const { completeRoundZero } = require("../test/src/GameV2UpgradeTestHelpers.js");
const { waitForTransactionReceipt } = require("../src/Helpers.js");

async function pollImplementationChange(proxyAddress_, previousImplementationAddress_) {
	for (let attempt_ = 0; attempt_ < 100; ++attempt_) {
		const implementationAddress_ = await hre.upgrades.erc1967.getImplementationAddress(proxyAddress_);
		if (implementationAddress_ !== previousImplementationAddress_) {
			return implementationAddress_;
		}
		await new Promise((resolve_) => setTimeout(resolve_, 200));
	}
	throw new Error(`The implementation of ${proxyAddress_} never changed from ${previousImplementationAddress_}.`);
}

async function upgradeGame(contracts_, snapshotIndex_, contractName_, previousImplementationAddress_) {
	const proxy_ = await withCodebaseSnapshotArtifacts(snapshotIndex_, async () => {
		const factory_ = await hre.ethers.getContractFactory(contractName_, contracts_.ownerSigner);
		return await hre.upgrades.upgradeProxy(
			contracts_.cosmicSignatureGameProxy,
			factory_,
			{ kind: "uups", call: "reinitialize" }
		);
	});
	const implementationAddress_ =
		await pollImplementationChange(contracts_.cosmicSignatureGameProxyAddress, previousImplementationAddress_);
	console.info(`${contractName_} implementation:`, implementationAddress_);
	return { proxy_, implementationAddress_ };
}

async function main() {
	// Same steps as `deployGameV1CompleteRoundZeroAndUpgradeToV2AndV3`, but with a
	// time bump after the fixture: on a live node, eth_call/estimateGas run against
	// the latest block, whose timestamp can still be a couple of seconds before the
	// round activation time the fixture just set.
	const contracts_ = { ...await loadFixtureDeployContractsForTesting(2n) };
	console.info("V1 stack deployed. Game proxy:", contracts_.cosmicSignatureGameProxyAddress);
	await hre.ethers.provider.send("evm_increaseTime", [30]);
	await hre.ethers.provider.send("evm_mine");
	await completeRoundZero(contracts_);
	console.info("Round 0 completed (bid + main prize claim).");

	const v2_ = await upgradeGame(
		contracts_, COSMIC_SIGNATURE_GAME_V2_SNAPSHOT_INDEX, "CosmicSignatureGameV2",
		contracts_.cosmicSignatureGameImplementationAddress
	);
	const v3_ = await upgradeGame(
		contracts_, COSMIC_SIGNATURE_GAME_V3_SNAPSHOT_INDEX, "CosmicSignatureGameV3",
		v2_.implementationAddress_
	);

	// Activate round 1 "now" so the game is playable on V3 right away.
	const latestBlock_ = await hre.ethers.provider.getBlock("latest");
	await waitForTransactionReceipt(
		v3_.proxy_.connect(contracts_.ownerSigner).setRoundActivationTime(BigInt(latestBlock_.timestamp) + 5n)
	);

	const report_ = {
		chainId: Number((await hre.ethers.provider.getNetwork()).chainId),
		rpcUrl: hre.network.config.url,
		cosmicSignatureGameProxyAddress: contracts_.cosmicSignatureGameProxyAddress,
		cosmicSignatureGameV3ImplementationAddress: v3_.implementationAddress_,
		cosmicSignatureTokenAddress: contracts_.cosmicSignatureTokenAddress,
		cosmicSignatureNftAddress: contracts_.cosmicSignatureNftAddress,
		randomWalkNftAddress: contracts_.randomWalkNftAddress,
		prizesWalletAddress: contracts_.prizesWalletAddress,
		stakingWalletCosmicSignatureNftAddress: contracts_.stakingWalletCosmicSignatureNftAddress,
		stakingWalletRandomWalkNftAddress: contracts_.stakingWalletRandomWalkNftAddress,
		marketingWalletAddress: contracts_.marketingWalletAddress,
		charityWalletAddress: contracts_.charityWalletAddress,
		cosmicSignatureDaoAddress: contracts_.cosmicSignatureDaoAddress,
		ownerAddress: contracts_.ownerSigner.address,
		deploymentTimeStamp: latestBlock_.timestamp,
	};
	const reportFilePath_ = nodePath.join(__dirname, "rehearsal-report.json");
	nodeFs.writeFileSync(reportFilePath_, JSON.stringify(report_, null, "\t") + "\n");
	console.info("Stage 1 done. The game proxy is running CosmicSignatureGameV3, round 1 activates in ~5 s.");
	console.info(JSON.stringify(report_, null, "\t"));
}

main().then(() => process.exit(0)).catch((error_) => { console.error(error_); process.exit(1); });

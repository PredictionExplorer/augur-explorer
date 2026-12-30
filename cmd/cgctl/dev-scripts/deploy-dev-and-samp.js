/**
 * Deploy the CosmicSignatureGame stack with dev-friendly short time settings,
 * then deploy two sample ERC20 contracts. Outputs CADDR, TSAMP1, TSAMP2 for
 * use by deploy-and-populate.sh.
 *
 * On the current V4-era repo (which carries V1/V2/V3 only as codebase
 * snapshots) the stack deploys through the repo's own snapshot test helpers,
 * mirroring mainnet history: V1 + round zero, upgrade to V2 and V3, one round
 * played ON V3 (the V4 ETH opening price derives from the previous round's
 * first-bid raffle weight, zero in V2- rounds), then the V4 upgrade with a
 * plain reinitialize. Requires a FRESH Hardhat node and a fresh TMPDIR (the
 * OpenZeppelin upgrades manifest); deploy-and-populate.sh provides the
 * latter. Older repos keep the legacy basicDeployment path below.
 *
 * Must be run from Cosmic-Signature repo with:
 *   cd /path/to/Cosmic-Signature
 *   NODE_PATH=$PWD/node_modules npx hardhat run /path/to/deploy-dev-and-samp.js --network localhost
 *
 * Uses scripts/Deploy.js from current working directory (Cosmic-Signature).
 */
const path = require("path");
const hre = require("hardhat");

// Dev-friendly time constants (short for fast tests)
const TIMEOUT_CLAIM_MAIN_PRIZE_SEC = 60;           // 1 minute to claim main prize
const MAIN_PRIZE_TIME_INCREMENT_SEC = 60;          // 1 minute per bid
const MAIN_PRIZE_TIME_INCREMENT_MICRO = BigInt(MAIN_PRIZE_TIME_INCREMENT_SEC) * 1_000_000n;
const INITIAL_DURATION_UNTIL_MAIN_PRIZE_DIVISOR = 10000000;
const CST_DUTCH_AUCTION_DURATION_DIVISOR = 3600;   // short CST auction
const TIMEOUT_WITHDRAW_PRIZES_SEC = 3600;          // 1 hour for PrizesWallet
// Short delay before first round activates so populate.js can run admin config during this window (then sleep and proceed)
const ROUND_ACTIVATION_DELAY_SEC = 5;

// ---------------------------------------------------------------------------
// Snapshot-based deployment (the current V4-era repo): the repo carries no V1
// game contract anymore — V1/V2/V3 exist only as codebase-snapshot artifacts,
// and the repo's own test helpers deploy/upgrade through them. Mirrors the
// backend's scripts/v4-upgrade-rehearsal/rehearsal-stage1-deploy-v3.js, then
// continues to V4 (plain reinitialize) and hands every ownable to the node's
// account #0 so populate.js's fixed signer set stays the admin.
// Requires a FRESH Hardhat node (the fixture warps the chain clock) and a
// fresh TMPDIR (OpenZeppelin upgrades manifest); deploy-and-populate.sh
// provides the TMPDIR, the fresh node is on the caller.
// ---------------------------------------------------------------------------
function tryRequire(modulePath) {
    try { return require(modulePath); } catch (e) { return null; }
}

function loadSnapshotHelpers() {
    const repoRoot = process.cwd();
    const cth = tryRequire(path.join(repoRoot, "src", "ContractTestingHelpers.js"));
    // Renamed upstream at 57a6f817; support worktrees on either side.
    let csh = null;
    for (const name of ["CodebaseSnapshotTestingHelpers.js", "CodebaseSnapshotTestHelpers.js"]) {
        csh = tryRequire(path.join(repoRoot, "src", name));
        if (csh) break;
    }
    const gv2h = tryRequire(path.join(repoRoot, "test", "src", "GameV2UpgradeTestHelpers.js"));
    if (cth && csh && gv2h) return { cth, csh, gv2h };
    return null;
}

async function pollImplementationChange(proxyAddress, previousImplementationAddress) {
    for (let attempt = 0; attempt < 100; ++attempt) {
        const implementationAddress = await hre.upgrades.erc1967.getImplementationAddress(proxyAddress);
        if (implementationAddress !== previousImplementationAddress) return implementationAddress;
        await new Promise((resolve) => setTimeout(resolve, 200));
    }
    throw new Error("The implementation of " + proxyAddress + " never changed from " + previousImplementationAddress + ".");
}

async function deployViaCodebaseSnapshots(helpers, nodeOwner) {
    const { cth, csh, gv2h } = helpers;
    const g = { gasLimit: 1000000 };
    const gq = { gasLimit: 12000000 };

    const contracts = { ...await cth.loadFixtureDeployContractsForTesting(2n) };
    const fixtureOwner = contracts.ownerSigner;
    const proxyAddr = contracts.cosmicSignatureGameProxyAddress;
    console.log("V1 stack deployed from the codebase snapshot. Game proxy: " + proxyAddr);
    // Live-node quirk: eth_call/estimateGas run against the latest mined
    // block, which can still precede the activation time the fixture set.
    await hre.network.provider.send("evm_increaseTime", [30]);
    await hre.network.provider.send("evm_mine");
    await gv2h.completeRoundZero(contracts);
    console.log("Round zero completed on V1 (bid + main prize claim).");

    let previousImpl = contracts.cosmicSignatureGameImplementationAddress;
    let proxy = contracts.cosmicSignatureGameProxy;
    for (const [snapshotIndex, contractName] of [
        [csh.COSMIC_SIGNATURE_GAME_V2_SNAPSHOT_INDEX, "CosmicSignatureGameV2"],
        [csh.COSMIC_SIGNATURE_GAME_V3_SNAPSHOT_INDEX, "CosmicSignatureGameV3"],
    ]) {
        proxy = await csh.withCodebaseSnapshotArtifacts(snapshotIndex, async () => {
            const factory = await hre.ethers.getContractFactory(contractName, fixtureOwner);
            return await hre.upgrades.upgradeProxy(contracts.cosmicSignatureGameProxy, factory, { kind: "uups", call: "reinitialize" });
        });
        previousImpl = await pollImplementationChange(proxyAddr, previousImpl);
        console.log("Proxy upgraded to " + contractName + ".");
    }

    // V4 derives a round's ETH Dutch-auction opening price from the PREVIOUS
    // round's first-bid raffle weight (x2, Comment-202503084), zero in V2-
    // rounds (Comment-202612176): one full round must be played ON V3 before
    // the upgrade, or the first V4 getNextEthBidPrice() asserts.
    console.log("Playing round one on V3 (seeds the V4 opening-price derivation)...");
    const blockV3 = await hre.ethers.provider.getBlock("latest");
    await (await proxy.connect(fixtureOwner).setRoundActivationTime(BigInt(blockV3.timestamp) + 2n, g)).wait();
    await hre.network.provider.send("evm_increaseTime", [30]);
    await hre.network.provider.send("evm_mine");
    const v3BidPrice = await proxy.getNextEthBidPrice();
    await (await proxy.connect(fixtureOwner).bidWithEth(-1, "round one on V3", 0, { value: (v3BidPrice * 125n) / 100n, ...gq })).wait();
    const v3PrizeTime = await proxy.mainPrizeTime();
    await hre.network.provider.send("evm_setNextBlockTimestamp", [Number(v3PrizeTime) + 1]);
    await hre.network.provider.send("evm_mine");
    await (await proxy.connect(fixtureOwner).claimMainPrize(gq)).wait();
    console.log("Round one claimed on V3 (roundNum=" + (await proxy.roundNum()) + ").");

    // Freeze the round inactive for the V4 upgrade (_authorizeUpgrade is
    // _onlyRoundIsInactive), then upgrade with the repo's CURRENT artifact.
    const blockFreeze = await hre.ethers.provider.getBlock("latest");
    await (await proxy.connect(fixtureOwner).setRoundActivationTime(BigInt(blockFreeze.timestamp) + 1000000n, g)).wait();
    const v4Factory = await hre.ethers.getContractFactory("CosmicSignatureGameV4", fixtureOwner);
    proxy = await hre.upgrades.upgradeProxy(proxy, v4Factory, { kind: "uups", call: "reinitialize" });
    await pollImplementationChange(proxyAddr, previousImpl);
    console.log("Proxy upgraded to CosmicSignatureGameV4 (plain reinitialize; the art-auction V4 iteration is retired).");

    // The fixture owns everything through its fixed dev key; populate.js
    // administers through the node's well-known account #0. Hand over every
    // ownable it touches.
    const ownables = [
        ["game proxy", proxy],
        ["PrizesWallet", await hre.ethers.getContractAt("PrizesWalletV2", contracts.prizesWalletAddress, fixtureOwner)],
        ["CharityWallet", await hre.ethers.getContractAt("CharityWallet", contracts.charityWalletAddress, fixtureOwner)],
        ["MarketingWallet", await hre.ethers.getContractAt("MarketingWallet", contracts.marketingWalletAddress, fixtureOwner)],
        ["CosmicSignatureNft", await hre.ethers.getContractAt("CosmicSignatureNft", contracts.cosmicSignatureNftAddress, fixtureOwner)],
        ["StakingWalletCosmicSignatureNft", await hre.ethers.getContractAt("StakingWalletCosmicSignatureNft", contracts.stakingWalletCosmicSignatureNftAddress, fixtureOwner)],
        ["StakingWalletRandomWalkNft", await hre.ethers.getContractAt("StakingWalletRandomWalkNft", contracts.stakingWalletRandomWalkNftAddress, fixtureOwner)],
    ];
    for (const [label, contract] of ownables) {
        try {
            await (await contract.connect(fixtureOwner).transferOwnership(nodeOwner.address, g)).wait();
            console.log("  ownership of " + label + " -> " + nodeOwner.address);
        } catch (e) {
            console.log("  " + label + ": no transferable ownership (" + String(e.message || e).slice(0, 80) + ")");
        }
    }

    const prizesWallet = await hre.ethers.getContractAt("PrizesWalletV2", contracts.prizesWalletAddress, nodeOwner);
    return { cosmicGameProxy: proxy.connect(nodeOwner), prizesWallet };
}

async function main() {
    const [owner] = await hre.ethers.getSigners();

    const snapshotHelpers = loadSnapshotHelpers();
    if (snapshotHelpers) {
        console.log("Repo ships codebase-snapshot test helpers; deploying V1->V2->V3 (+round each on V1 and V3) ->V4.");
        const { cosmicGameProxy, prizesWallet } = await deployViaCodebaseSnapshots(snapshotHelpers, owner);
        await configureAndPrint(cosmicGameProxy, prizesWallet, owner);
        return;
    }

    // Legacy path (V1/V2/V3-era repos that still carry the full contract set):
    // prefer the repo's own scripts/Deploy.js (V2-era layout); the V3 repos
    // use a task-based deployment instead, so fall back to the V3-compatible
    // Deploy.js that lives next to this script.
    const fs = require("fs");
    let deployJsPath = path.join(process.cwd(), "scripts", "Deploy.js");
    if (!fs.existsSync(deployJsPath)) {
        deployJsPath = path.join(__dirname, "Deploy.js");
        console.log("Repo has no scripts/Deploy.js; using " + deployJsPath);
    }
    const { basicDeployment } = require(deployJsPath);

    // Deploy with future activation (activationTime=1) so round stays inactive; we set dev params then activate
    console.log("Deploying CosmicSignatureGame stack (basicDeployment, activation in future)...");
    const result = await basicDeployment(owner, "", 1, "", false, true);
    let { cosmicGameProxy, prizesWallet } = result;
    const cosmicGameAddr = await cosmicGameProxy.getAddress();

    // Mirror the mainnet history when the repo ships V2/V3 game contracts:
    // the V1->V2 upgrade reuses V1 storage slots with renamed fields and assumes
    // a completed round zero (the repo's own test helpers do
    // deployV1 -> completeRoundZero -> upgradeToV2 -> upgradeToV3).
    let gameVersion = 1;
    try {
        await hre.ethers.getContractFactory("CosmicSignatureGameV2", owner);
        await hre.ethers.getContractFactory("CosmicSignatureGameV3", owner);
        gameVersion = 3;
    } catch (e) { /* V1-only repo; leave the proxy as deployed */ }
    if (gameVersion === 3) {
        // The current V4 (20261109_v4 branch) upgrades with a plain
        // reinitialize(); the earlier art-auction iteration (initializeV4
        // with auction + ChaosZero market args) is retired and its
        // companion contracts no longer exist in the repo.
        try {
            await hre.ethers.getContractFactory("CosmicSignatureGameV4", owner);
            gameVersion = 4;
        } catch (e) { /* V3 repo; stop the upgrade chain at V3 */ }
    }

    if (gameVersion >= 3) {
        console.log("Completing round zero on V1 (required before the V2 upgrade)...");
        const gq = { gasLimit: 12000000 };
        const block0 = await hre.ethers.provider.getBlock("latest");
        await (await cosmicGameProxy.connect(owner).setRoundActivationTime(block0.timestamp + 1, { gasLimit: 1000000 })).wait();
        await hre.network.provider.send("evm_increaseTime", [2]);
        await hre.network.provider.send("evm_mine");
        await (await cosmicGameProxy.connect(owner).bidWithEth(-1, "round zero", { value: hre.ethers.parseEther("1"), ...gq })).wait();
        const mainPrizeTime = await cosmicGameProxy.mainPrizeTime();
        await hre.network.provider.send("evm_setNextBlockTimestamp", [Number(mainPrizeTime) + 1]);
        await hre.network.provider.send("evm_mine");
        await (await cosmicGameProxy.connect(owner).claimMainPrize(gq)).wait();
        console.log("Round zero claimed (roundNum=" + (await cosmicGameProxy.roundNum()) + ").");

        // _authorizeUpgrade is _onlyRoundIsInactive and the post-claim inactive
        // window can be very short on a real-time node: freeze the round
        // inactive before upgrading (reactivated with dev settings below).
        const blockC = await hre.ethers.provider.getBlock("latest");
        await (await cosmicGameProxy.connect(owner).setRoundActivationTime(blockC.timestamp + 1000000, { gasLimit: 1000000 })).wait();

        for (const upgradeName of ["CosmicSignatureGameV2", "CosmicSignatureGameV3"]) {
            const factory = await hre.ethers.getContractFactory(upgradeName, owner);
            cosmicGameProxy = await hre.upgrades.upgradeProxy(cosmicGameProxy, factory, {
                kind: "uups",
                call: "reinitialize",
            });
            await cosmicGameProxy.waitForDeployment();
            console.log("Proxy upgraded to " + upgradeName + ".");
        }

        if (gameVersion === 4) {
            // V4 derives a round's ETH Dutch-auction opening price from the
            // PREVIOUS round's first-bid raffleCumulativeWeight (x2,
            // Comment-202503084) — a field that "remains zero in V2-"
            // (Comment-202612176). At least one full round must therefore be
            // played ON V3 before the upgrade, or the first V4
            // getNextEthBidPrice() hits assert(openingPrice > 0) in
            // ENABLE_ASSERTS builds (and quotes 0 otherwise). Mirrors the
            // repo's own CosmicSignatureGame-All-Versions-Upgrade.js and the
            // backend's v4-upgrade-rehearsal stage 1.
            console.log("Playing round one on V3 (seeds the V4 opening-price derivation)...");
            const blockV3 = await hre.ethers.provider.getBlock("latest");
            await (await cosmicGameProxy.connect(owner).setRoundActivationTime(blockV3.timestamp + 1, { gasLimit: 1000000 })).wait();
            await hre.network.provider.send("evm_increaseTime", [2]);
            await hre.network.provider.send("evm_mine");
            const v3BidPrice = await cosmicGameProxy.getNextEthBidPrice();
            // V3 signature: bidWithEth(randomWalkNftId, message, bidCstRewardAmountMinLimit)
            await (await cosmicGameProxy.connect(owner).bidWithEth(-1, "round one on V3", 0, { value: (v3BidPrice * 125n) / 100n, ...gq })).wait();
            const v3PrizeTime = await cosmicGameProxy.mainPrizeTime();
            await hre.network.provider.send("evm_setNextBlockTimestamp", [Number(v3PrizeTime) + 1]);
            await hre.network.provider.send("evm_mine");
            await (await cosmicGameProxy.connect(owner).claimMainPrize(gq)).wait();
            console.log("Round one claimed on V3 (roundNum=" + (await cosmicGameProxy.roundNum()) + ").");
            const blockV3b = await hre.ethers.provider.getBlock("latest");
            await (await cosmicGameProxy.connect(owner).setRoundActivationTime(blockV3b.timestamp + 1000000, { gasLimit: 1000000 })).wait();

            const v4Factory = await hre.ethers.getContractFactory("CosmicSignatureGameV4", owner);
            cosmicGameProxy = await hre.upgrades.upgradeProxy(cosmicGameProxy, v4Factory, {
                kind: "uups",
                call: "reinitialize",
            });
            await cosmicGameProxy.waitForDeployment();
            console.log("Proxy upgraded to CosmicSignatureGameV4 (plain reinitialize; the art-auction V4 iteration is retired).");
        }
    }

    await configureAndPrint(cosmicGameProxy, prizesWallet, owner);
}

/** Shared tail of both deployment paths: dev time params, Samp tokens, output. */
async function configureAndPrint(cosmicGameProxy, prizesWallet, owner) {
    const cosmicGameAddr = await cosmicGameProxy.getAddress();
    console.log("Setting dev-friendly time parameters (round still inactive)...");
    const g = { gasLimit: 1000000 };

    // Setter names differ per contract version (e.g. setCstDutchAuctionDurationDivisor
    // is V1-only; V3 reverts the V2 CST-auction setters with NotImplemented).
    async function trySet(contract, fnName, value) {
        const fn = contract.connect(owner)[fnName];
        if (typeof fn !== "function") {
            console.log(`  ${fnName}: not present on this contract version; skipped`);
            return;
        }
        try {
            await (await fn(value, g)).wait();
            console.log(`  ${fnName}(${value})`);
        } catch (e) {
            console.warn(`  ${fnName}: reverted; skipped (${String(e.message || e).slice(0, 100)})`);
        }
    }
    await trySet(cosmicGameProxy, "setTimeoutDurationToClaimMainPrize", TIMEOUT_CLAIM_MAIN_PRIZE_SEC);
    await trySet(cosmicGameProxy, "setMainPrizeTimeIncrementInMicroSeconds", MAIN_PRIZE_TIME_INCREMENT_MICRO);
    await trySet(cosmicGameProxy, "setInitialDurationUntilMainPrizeDivisor", INITIAL_DURATION_UNTIL_MAIN_PRIZE_DIVISOR);
    await trySet(cosmicGameProxy, "setCstDutchAuctionDurationDivisor", CST_DUTCH_AUCTION_DURATION_DIVISOR);
    await (await prizesWallet.connect(owner).setTimeoutDurationToWithdrawPrizes(TIMEOUT_WITHDRAW_PRIZES_SEC, g)).wait();

    // Delay before first round activates so populate can run admin setters during this window (see claim-and-configure.sh pattern)
    await (await cosmicGameProxy.connect(owner).setDelayDurationBeforeRoundActivation(ROUND_ACTIVATION_DELAY_SEC, g)).wait();
    const block = await hre.ethers.provider.getBlock("latest");
    try {
        console.log("Setting round activation in " + ROUND_ACTIVATION_DELAY_SEC + " seconds (config window for populate)...");
        const activationTs = BigInt(block.timestamp) + BigInt(ROUND_ACTIVATION_DELAY_SEC);
        await (await cosmicGameProxy.connect(owner).setRoundActivationTime(activationTs, g)).wait();
    } catch (err) {
        console.warn("setRoundActivationTime(now+" + ROUND_ACTIVATION_DELAY_SEC + ") failed (round may already be active):", err.message || err);
        console.warn("Continuing: Samp deploy and populate will run; populate will skip admin config if round is active.");
    }

    console.log("Deploying sample ERC20 contracts...");
    // The available test-token artifact differs per repo: "Samp" (V2-era,
    // sometimes with name/symbol args) or "FuzzTestMockErc20" (V3 repos).
    async function deploySample(label) {
        const attempts = [
            ["Samp", []],
            ["Samp", ["ERC20 Token " + label, label]],
            ["FuzzTestMockErc20", []],
        ];
        for (const [name, args] of attempts) {
            try {
                const factory = await hre.ethers.getContractFactory(name);
                const t = await factory.connect(owner).deploy(...args);
                await t.waitForDeployment();
                return t;
            } catch (e) { /* try the next variant */ }
        }
        throw new Error("no deployable sample ERC20 artifact (tried Samp, FuzzTestMockErc20)");
    }
    const samp1 = await deploySample("SAMP1");
    const samp2 = await deploySample("SAMP2");
    const tsamp1 = await samp1.getAddress();
    const tsamp2 = await samp2.getAddress();

    console.log("");
    console.log("CADDR=" + cosmicGameAddr);
    console.log("TSAMP1=" + tsamp1);
    console.log("TSAMP2=" + tsamp2);
}

main()
    .then(() => process.exit(0))
    .catch((err) => {
        console.error(err);
        process.exit(1);
    });

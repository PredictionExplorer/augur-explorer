/**
 * !!! OUTDATED — targets the RETIRED art-auction iteration of V4. The current
 * V4 (branch 20261109_v4, ac3ac592+) removed CosmicSignatureArtAuction and
 * the ChaosZero market binding entirely and upgrades with plain
 * reinitialize() instead of initializeV4(artAuction, chaosZeroMarket), so
 * this script cannot run against the current contracts. It also predates the
 * V4 requirement that at least one round completes ON V3 before the upgrade
 * (the ETH Dutch-auction opening price derives from the previous round's
 * first-bid raffle weight, zero for V2- rounds). For local V4 deployments
 * use scripts/v4-upgrade-rehearsal/ in the backend repo; rewrite this script
 * once the V4 contracts freeze.
 *
 * Clean V4 installation: deploy the CosmicSignatureGame stack with its
 * production parameters, mirror the mainnet upgrade history (V1 round zero,
 * then V2 -> V3 -> V4 with the art auction), and stop — no dev timer
 * overrides, no sample ERC20s, no synthetic rounds. For a player-facing
 * server; development testing keeps using deploy-dev-and-samp.js +
 * populate.js.
 *
 * Must be run from the Cosmic-Signature V4 repo:
 *   cd /path/to/Cosmic-Signature
 *   NODE_PATH=$PWD/node_modules npx hardhat run /path/to/deploy-clean-v4.js --network <net>
 *
 * Environment:
 *   ACTIVATION_DELAY_SEC   seconds from the last deploy block until round 1
 *                          opens for bidding (default 300).
 *   CHAOSZERO_MARKET_ADDR  a real ChaosZero market to bind in initializeV4;
 *                          when unset a ChaosZeroBindingTestDouble pair is
 *                          deployed (the real market is a separate project).
 *
 * Output ends with every deployed address and the cg_contracts INSERT the
 * indexer database needs (same column order populate.js prints).
 *
 * Note: completing round zero is not optional — the V1->V2 upgrade reuses
 * V1 storage slots and assumes a finished round zero, exactly as happened
 * on mainnet. The deployer makes one 1 ETH bid and claims it; that single
 * historical round is part of a faithful installation.
 */
const path = require("path");
const fs = require("fs");
const hre = require("hardhat");

const ACTIVATION_DELAY_SEC = Number(process.env.ACTIVATION_DELAY_SEC || 300);
const EIP1967_IMPL_SLOT = "0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc";

async function implementationOf(proxyAddr) {
    const implBytes = await hre.ethers.provider.getStorage(proxyAddr, EIP1967_IMPL_SLOT);
    return hre.ethers.AbiCoder.defaultAbiCoder().decode(["address"], implBytes)[0];
}

async function main() {
    const [owner] = await hre.ethers.getSigners();

    // Prefer the repo's own scripts/Deploy.js; fall back to the V3-compatible
    // copy that lives next to this script (same resolution as the dev deploy).
    let deployJsPath = path.join(process.cwd(), "scripts", "Deploy.js");
    if (!fs.existsSync(deployJsPath)) {
        deployJsPath = path.join(__dirname, "Deploy.js");
        console.log("Repo has no scripts/Deploy.js; using " + deployJsPath);
    }
    const { basicDeployment } = require(deployJsPath);

    console.log("Deploying CosmicSignatureGame stack (production parameters, activation held)...");
    const c = await basicDeployment(owner, "", 1, "", false, true);
    let { cosmicGameProxy } = c;
    const cosmicGameAddr = await cosmicGameProxy.getAddress();

    // The V2 upgrade assumes a completed round zero (mainnet history): one
    // bid, main-prize wait, claim. Done with the chain's own clock warped
    // forward; on a fresh chain this is the only time manipulation.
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

    // _authorizeUpgrade requires an inactive round; freeze it far in the
    // future for the whole upgrade chain, then set the real opening below.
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

    console.log("Deploying CosmicSignatureArtAuction...");
    const nftAddr = await cosmicGameProxy.nft();
    const tokenAddr = await cosmicGameProxy.token();
    const auctionFactory = await hre.ethers.getContractFactory("CosmicSignatureArtAuction", owner);
    const artAuction = await auctionFactory.deploy(cosmicGameAddr, nftAddr);
    await artAuction.waitForDeployment();
    const artAuctionAddr = await artAuction.getAddress();

    let czMarketAddr = (process.env.CHAOSZERO_MARKET_ADDR || "").trim();
    if (czMarketAddr) {
        console.log("Binding the provided ChaosZero market: " + czMarketAddr);
    } else {
        console.log("No CHAOSZERO_MARKET_ADDR; deploying a ChaosZeroBindingTestDouble pair...");
        const doubleFactory = await hre.ethers.getContractFactory("ChaosZeroBindingTestDouble", owner);
        const czSource = await doubleFactory.deploy(cosmicGameAddr, tokenAddr, hre.ethers.ZeroAddress);
        await czSource.waitForDeployment();
        const czMarket = await doubleFactory.deploy(cosmicGameAddr, tokenAddr, await czSource.getAddress());
        await czMarket.waitForDeployment();
        czMarketAddr = await czMarket.getAddress();
    }

    const v4Factory = await hre.ethers.getContractFactory("CosmicSignatureGameV4", owner);
    cosmicGameProxy = await hre.upgrades.upgradeProxy(cosmicGameProxy, v4Factory, {
        kind: "uups",
        call: { fn: "initializeV4", args: [artAuctionAddr, czMarketAddr] },
    });
    await cosmicGameProxy.waitForDeployment();
    console.log("Proxy upgraded to CosmicSignatureGameV4.");

    const boundAuction = await cosmicGameProxy.artAuction();
    if (boundAuction.toLowerCase() !== artAuctionAddr.toLowerCase()) {
        throw new Error("game.artAuction() != deployed auction: " + boundAuction);
    }

    // Open for players: production timers, just a scheduled first round.
    const blockA = await hre.ethers.provider.getBlock("latest");
    const activationTs = blockA.timestamp + ACTIVATION_DELAY_SEC;
    await (await cosmicGameProxy.connect(owner).setRoundActivationTime(activationTs, { gasLimit: 1000000 })).wait();
    console.log("Round 1 opens at unix " + activationTs + " (in " + ACTIVATION_DELAY_SEC + "s).");

    const implementationAddr = await implementationOf(cosmicGameAddr);
    const daoAddr = await c.cosmicDAO.getAddress();
    const marketingAddr = await c.marketingWallet.getAddress();

    console.log("");
    console.log("CosmicGame proxy:          " + cosmicGameAddr);
    console.log("V4 implementation:         " + implementationAddr);
    console.log("CosmicSignature NFT:       " + (await c.cosmicSignature.getAddress()));
    console.log("CosmicToken:               " + (await c.cosmicToken.getAddress()));
    console.log("DAO:                       " + daoAddr);
    console.log("CharityWallet:             " + (await c.charityWallet.getAddress()));
    console.log("PrizesWallet:              " + (await c.prizesWallet.getAddress()));
    console.log("RandomWalk NFT:            " + (await c.randomWalkNFT.getAddress()));
    console.log("Staking wallet (CST NFT):  " + (await c.stakingWalletCosmicSignatureNft.getAddress()));
    console.log("Staking wallet (RWalk):    " + (await c.stakingWalletRandomWalkNft.getAddress()));
    console.log("MarketingWallet:           " + marketingAddr);
    console.log("CosmicSignatureArtAuction: " + artAuctionAddr);
    console.log("ChaosZero market:          " + czMarketAddr);
    console.log("");
    console.log("-- SQL INSERT for cg_contracts (cosmic_game_addr, cosmic_signature_addr, cosmic_token_addr, cosmic_dao_addr, charity_wallet_addr, prizes_wallet_addr, random_walk_addr, staking_wallet_cst_addr, staking_wallet_rwalk_addr, marketing_wallet_addr, implementation_addr):");
    console.log(
        "INSERT INTO cg_contracts VALUES(" +
        `'${cosmicGameAddr}',` +
        `'${await c.cosmicSignature.getAddress()}',` +
        `'${await c.cosmicToken.getAddress()}',` +
        `'${daoAddr}',` +
        `'${await c.charityWallet.getAddress()}',` +
        `'${await c.prizesWallet.getAddress()}',` +
        `'${await c.randomWalkNFT.getAddress()}',` +
        `'${await c.stakingWalletCosmicSignatureNft.getAddress()}',` +
        `'${await c.stakingWalletRandomWalkNft.getAddress()}',` +
        `'${marketingAddr}',` +
        `'${implementationAddr}')`
    );
    console.log("");
}

main()
    .then(() => process.exit(0))
    .catch((err) => {
        console.error(err);
        process.exit(1);
    });

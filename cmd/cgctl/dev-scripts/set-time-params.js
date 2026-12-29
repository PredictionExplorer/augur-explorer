// Adjust the game's time parameters on a running dev chain (works on V2, V3 and V4).
//
// Usage (from the Cosmic-Signature repo, so hardhat + artifacts resolve):
//   CADDR=0x... TIME_INCREMENT_SEC=300 ROUND_DELAY_SEC=600 \
//     npx hardhat run <path>/set-time-params.js --network hardhat_on_localhost
//
// Env vars (set only the ones you want to change):
//   CADDR               game proxy address (required)
//   TIME_INCREMENT_SEC  per-bid main prize time bump, seconds
//   ROUND_DELAY_SEC     delay before the next round activates after a round ends, seconds
//   TIMEOUT_CLAIM_SEC   anyone-can-claim timeout after main prize time, seconds
//   INITIAL_DURATION_SEC  countdown armed by the FIRST bid of a round, seconds
//   ACTIVATION_DELAY_SEC  when the round has to be deactivated to apply a change,
//                         re-activate it this many seconds later (default 5)
//
// Constraints (enforced by the contracts):
//   - ROUND_DELAY_SEC is onlyOwner and can be changed at any time.
//   - TIME_INCREMENT_SEC and TIMEOUT_CLAIM_SEC require an inactive round. If the
//     current round is active but has NO bids, this script temporarily deactivates
//     it, applies the change, and re-activates it. If a bid has already been placed
//     in the current round, the change is impossible until the round completes —
//     the script aborts with a message; claim the main prize first, then re-run
//     during the between-rounds window.

"use strict";

const hre = global.hre ?? require("hardhat");

const CADDR = process.env.CADDR;
const ACTIVATION_DELAY_SEC = BigInt(process.env.ACTIVATION_DELAY_SEC || "5");

// The V4-upgrade rehearsal fixture (Cosmic-Signature src/ContractTestingHelpers.js)
// owns the game with this fixed dev-only key (funded by rehearsal stage 1);
// the old V3 playground used the node's account 0 instead.
const FIXTURE_OWNER_PRIVATE_KEY = "0x76ca1febfcbf4447a32f397ba08d768582bb8fce17cc434f8b667c2a4c81ea50";

const GAME_ABI = [
    "function owner() view returns (address)",
    "function roundNum() view returns (uint256)",
    "function roundActivationTime() view returns (uint256)",
    "function lastBidderAddress() view returns (address)", // V3- only
    "function getLastBidderAddress() view returns (address)", // V4+ only
    "function mainPrizeTimeIncrementInMicroSeconds() view returns (uint256)",
    "function delayDurationBeforeRoundActivation() view returns (uint256)",
    "function timeoutDurationToClaimMainPrize() view returns (uint256)",
    "function initialDurationUntilMainPrizeDivisor() view returns (uint256)",
    "function setMainPrizeTimeIncrementInMicroSeconds(uint256)",
    "function setDelayDurationBeforeRoundActivation(uint256)",
    "function setTimeoutDurationToClaimMainPrize(uint256)",
    "function setInitialDurationUntilMainPrizeDivisor(uint256)",
    "function setRoundActivationTime(uint256)",
];

async function printValues(game, header) {
    const incrementMicroSec = await game.mainPrizeTimeIncrementInMicroSeconds();
    const divisor = await game.initialDurationUntilMainPrizeDivisor();
    console.log(header);
    console.log(`  mainPrizeTimeIncrement          = ${incrementMicroSec / 1_000_000n} s`);
    console.log(`  delayDurationBeforeRoundActivation = ${await game.delayDurationBeforeRoundActivation()} s`);
    console.log(`  timeoutDurationToClaimMainPrize = ${await game.timeoutDurationToClaimMainPrize()} s`);
    console.log(`  initialDurationUntilMainPrize   = ${incrementMicroSec / divisor} s (divisor=${divisor})`);
}

// The setters are onlyOwner; pick whichever available signer matches owner():
// OWNER_PKEY_HEX (if set), the rehearsal fixture's fixed dev key, then the
// node's unlocked accounts (the old playground's owner was account 0).
async function resolveOwnerSigner(game) {
    const ownerAddress = await game.owner();
    const candidates = [];
    if (process.env.OWNER_PKEY_HEX) {
        candidates.push(new hre.ethers.Wallet(process.env.OWNER_PKEY_HEX, hre.ethers.provider));
    }
    candidates.push(new hre.ethers.Wallet(FIXTURE_OWNER_PRIVATE_KEY, hre.ethers.provider));
    candidates.push(...await hre.ethers.getSigners());
    for (const candidate of candidates) {
        if (await candidate.getAddress() === ownerAddress) {
            return candidate;
        }
    }
    throw new Error(
        `none of the available signers is the game owner ${ownerAddress} — set OWNER_PKEY_HEX`,
    );
}

async function main() {
    if (!CADDR) {
        throw new Error("CADDR env var is required (game proxy address).");
    }
    const readOnlyGame = new hre.ethers.Contract(CADDR, GAME_ABI, hre.ethers.provider);
    const owner = await resolveOwnerSigner(readOnlyGame);
    console.log(`owner signer = ${await owner.getAddress()}`);
    const game = readOnlyGame.connect(owner);
    const g = { gasLimit: 30_000_000 };

    const roundNum = await game.roundNum();
    const activationTime = await game.roundActivationTime();
    // V4 replaced the lastBidderAddress storage getter with the
    // getLastBidderAddress() view; fall back for V3- chains.
    let lastBidder;
    try {
        lastBidder = await game.getLastBidderAddress();
    } catch {
        lastBidder = await game.lastBidderAddress();
    }
    // The chain may be idle (auto-mine, no interval mining), leaving the latest
    // block timestamp stale. The next transaction gets a wall-clock timestamp,
    // so judge round activity against wall-clock time.
    const latestBlock = await hre.ethers.provider.getBlock("latest");
    const now = BigInt(Math.max(Number(latestBlock.timestamp), Math.floor(Date.now() / 1000)));
    const roundIsActive = now >= activationTime;
    const hasBids = lastBidder !== hre.ethers.ZeroAddress;

    console.log(`roundNum=${roundNum} active=${roundIsActive} hasBids=${hasBids}`);
    await printValues(game, "Current values:");

    // Changes that are allowed at any time.
    if (process.env.ROUND_DELAY_SEC != null) {
        const v = BigInt(process.env.ROUND_DELAY_SEC);
        await (await game.setDelayDurationBeforeRoundActivation(v, g)).wait();
        console.log(`Set delayDurationBeforeRoundActivation = ${v} s`);
    }

    // Changes that require an inactive round.
    const inactiveOnlyChanges = [];
    if (process.env.TIME_INCREMENT_SEC != null) {
        const v = BigInt(process.env.TIME_INCREMENT_SEC);
        inactiveOnlyChanges.push({
            label: `mainPrizeTimeIncrement = ${v} s`,
            apply: () => game.setMainPrizeTimeIncrementInMicroSeconds(v * 1_000_000n, g),
        });
    }
    if (process.env.TIMEOUT_CLAIM_SEC != null) {
        const v = BigInt(process.env.TIMEOUT_CLAIM_SEC);
        inactiveOnlyChanges.push({
            label: `timeoutDurationToClaimMainPrize = ${v} s`,
            apply: () => game.setTimeoutDurationToClaimMainPrize(v, g),
        });
    }
    if (process.env.INITIAL_DURATION_SEC != null) {
        const v = BigInt(process.env.INITIAL_DURATION_SEC);
        inactiveOnlyChanges.push({
            label: `initialDurationUntilMainPrize = ${v} s`,
            // initialDuration(s) = mainPrizeTimeIncrement(μs) / divisor. Read the
            // increment at apply time so a TIME_INCREMENT_SEC change in the same
            // run (applied above, arrays are ordered) is taken into account.
            apply: async () => {
                const incrementMicroSec = await game.mainPrizeTimeIncrementInMicroSeconds();
                return game.setInitialDurationUntilMainPrizeDivisor(incrementMicroSec / v, g);
            },
        });
    }

    if (inactiveOnlyChanges.length > 0) {
        let mustReactivate = false;
        if (roundIsActive) {
            if (hasBids) {
                console.error(
                    "ERROR: a bid has already been placed in the current round, so the round " +
                    "cannot be deactivated and TIME_INCREMENT_SEC / TIMEOUT_CLAIM_SEC cannot be " +
                    "changed now. Finish the round (claim the main prize), then re-run this " +
                    "script during the between-rounds window."
                );
                process.exit(1);
            }
            // Round is active but bid-free: park activation in the future, change, re-arm.
            await (await game.setRoundActivationTime(now + 86400n, g)).wait();
            console.log("Temporarily deactivated the round.");
            mustReactivate = true;
        }
        for (const change of inactiveOnlyChanges) {
            await (await change.apply()).wait();
            console.log(`Set ${change.label}`);
        }
        if (mustReactivate) {
            const blk = await hre.ethers.provider.getBlock("latest");
            const activationTs = BigInt(blk.timestamp) + ACTIVATION_DELAY_SEC;
            await (await game.setRoundActivationTime(activationTs, g)).wait();
            console.log(`Round re-activates at ${activationTs} (in ~${ACTIVATION_DELAY_SEC}s of chain time).`);
        }
    }

    await printValues(game, "New values:");
}

main().then(() => process.exit(0)).catch((e) => { console.error(e); process.exit(1); });

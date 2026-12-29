// Set the game's next ETH bid price to an arbitrary value on a dev chain by
// writing contract storage directly (hardhat_setStorageAt). No owner setter
// exists for prices, so this is dev-chain-only.
//
// Usage (from the Cosmic-Signature repo, so hardhat + artifacts resolve):
//   CADDR=0x... BID_PRICE_ETH=1 \
//     npx hardhat run <path>/set-bid-price.js --network hardhat_on_localhost
//
// Env vars:
//   CADDR          game proxy address (required)
//   BID_PRICE_ETH  target price of the NEXT ETH bid, in ETH (default 1)
//
// How it works. The effective price (getNextEthBidPrice) comes from one of
// two places:
//   - nextEthBidPrice            once the round has a bid — the getter
//                                returns it verbatim, so we write the
//                                target directly;
//   - the ETH Dutch auction      while the round has NO bids. What backs the
//     opening price              opening price depends on the game version:
//       * V4+: DERIVED as roundStats[roundNum - 1].bidsInfo[0]
//         .raffleCumulativeWeight * ETH_DUTCH_AUCTION_OPENING_PRICE_MULTIPLIER
//         (Comment-202503084); we write that weight (a nested-mapping slot,
//         computed from the roundStats base slot, not scanned).
//       * V3-: a storage variable (ethDutchAuctionBeginningBidPrice, renamed
//         ethDutchAuctionOpeningPrice in the refreshed V3 snapshot builds).
//     Either way the effective price is linear in what we write, so one
//     proportional correction calibrates a mid-decline auction to the target.
// Plain-variable storage slots are NOT hardcoded (the layout hides behind a
// 256-slot reserved gap and changes between versions). The script finds them
// by scanning the proxy storage for the variable's current value and
// confirming candidates with a write-marker probe through the getter. The V4
// raffle-weight slot is keccak-derived instead: the roundStats mapping base
// slot is brute-forced over the same range and confirmed with a probe.

"use strict";

const hre = global.hre ?? require("hardhat");

const CADDR = process.env.CADDR;
const MAX_SLOT = 2048; // scan this many slots; layout gap is 256, game vars follow
const SCAN_BATCH = 256;

// CosmicSignatureConstants.ETH_DUTCH_AUCTION_OPENING_PRICE_MULTIPLIER (V4+).
const ETH_DUTCH_AUCTION_OPENING_PRICE_MULTIPLIER = 2n;

const GAME_ABI = [
    "function roundNum() view returns (uint256)",
    "function roundActivationTime() view returns (uint256)",
    "function lastBidderAddress() view returns (address)", // V3- only
    "function getLastBidderAddress() view returns (address)", // V4+ only
    "function getNextEthBidPrice() view returns (uint256)",
    "function nextEthBidPrice() view returns (uint256)",
    "function ethDutchAuctionBeginningBidPrice() view returns (uint256)", // V3- (mainnet naming)
    "function ethDutchAuctionOpeningPrice() view returns (uint256)", // V3 refreshed-snapshot naming
    "function getBidInfoAt(uint256 roundNum_, uint256 bidIndex_) view returns (tuple(address bidderAddress, uint256 raffleCumulativeWeight))", // V4+ only
];

const word = (v) => hre.ethers.toBeHex(v, 32);

async function readSlot(provider, slot) {
    return BigInt(await provider.send("eth_getStorageAt", [CADDR, word(slot), "latest"]));
}

async function writeSlot(provider, slot, value) {
    await provider.send("hardhat_setStorageAt", [CADDR, word(slot), word(value)]);
}

// findSlot locates the storage slot backing a public variable: collect the
// slots holding the variable's current value, then write a marker into each
// candidate and keep the one the getter echoes back. Every probe restores
// the original word before moving on.
async function findSlot(provider, game, getterName) {
    const current = await game[getterName]();
    const candidates = [];
    for (let base = 0; base < MAX_SLOT; base += SCAN_BATCH) {
        const reads = [];
        for (let i = base; i < base + SCAN_BATCH; i++) {
            reads.push(readSlot(provider, i));
        }
        const values = await Promise.all(reads);
        values.forEach((v, j) => {
            if (v === current) {
                candidates.push(base + j);
            }
        });
    }
    if (candidates.length === 0) {
        throw new Error(`no slot in 0..${MAX_SLOT} holds the current value of ${getterName} (${current})`);
    }
    const marker = 0xC0FFEE0000000000000000000000000000000000000000000000000000n;
    for (const slot of candidates) {
        const original = await readSlot(provider, slot);
        await writeSlot(provider, slot, marker + BigInt(slot));
        const got = await game[getterName]();
        await writeSlot(provider, slot, original);
        if (got === marker + BigInt(slot)) {
            return slot;
        }
    }
    throw new Error(
        `${getterName}: none of the value-matching slots [${candidates}] responds to a write probe`,
    );
}

// Computes the slot of roundStats[round_].bidsInfo[bidIndex_] assuming the
// roundStats mapping lives at baseSlot_. Solidity layout: the RoundStats
// struct sits at keccak(round . base); its `numBids` occupies offset 0 and
// the `bidsInfo` mapping occupies offset 1, so a BidInfo entry sits at
// keccak(bidIndex . (structSlot + 1)) — bidderAddress first,
// raffleCumulativeWeight one word later.
function bidInfoSlot(round_, bidIndex_, baseSlot_) {
    const structSlot = BigInt(hre.ethers.keccak256(hre.ethers.concat([word(round_), word(baseSlot_)])));
    return BigInt(hre.ethers.keccak256(hre.ethers.concat([word(bidIndex_), word(structSlot + 1n)])));
}

// V4+: finds the storage slot of roundStats[round_].bidsInfo[0]
// .raffleCumulativeWeight by brute-forcing the roundStats base slot over the
// same 0..MAX_SLOT range the plain-variable scan uses, then confirming with a
// write-marker probe through getBidInfoAt.
async function findPrevRoundFirstBidWeightSlot(provider, game, round_, expectedBidder_, expectedWeight_) {
    const candidates = [];
    for (let base = 0; base < MAX_SLOT; base += SCAN_BATCH) {
        const reads = [];
        for (let i = base; i < base + SCAN_BATCH; i++) {
            reads.push(readSlot(provider, bidInfoSlot(round_, 0n, i) + 1n));
        }
        const values = await Promise.all(reads);
        values.forEach((v, j) => {
            if (v === expectedWeight_) {
                candidates.push(base + j);
            }
        });
    }
    const marker = 0xC0FFEE0000000000000000000000000000000000000000000000000000n;
    for (const base of candidates) {
        const weightSlot = bidInfoSlot(round_, 0n, base) + 1n;
        // The bidder address one word earlier must match too.
        const bidderWord = await readSlot(provider, weightSlot - 1n);
        if (hre.ethers.getAddress(hre.ethers.toBeHex(bidderWord & ((1n << 160n) - 1n), 20)) !== expectedBidder_) {
            continue;
        }
        const original = await readSlot(provider, weightSlot);
        await writeSlot(provider, weightSlot, marker + BigInt(base));
        const got = (await game.getBidInfoAt(round_, 0n)).raffleCumulativeWeight;
        await writeSlot(provider, weightSlot, original);
        if (got === marker + BigInt(base)) {
            return weightSlot;
        }
    }
    throw new Error(
        `roundStats base slot not found in 0..${MAX_SLOT} ` +
        `(looked for round ${round_} first-bid weight ${expectedWeight_})`,
    );
}

// Writes `write(value)` aiming for getNextEthBidPrice() == target, applying
// one proportional correction if the Dutch auction is mid-decline (the
// effective price is linear in the written value).
async function calibrate(game, target, firstValue, write) {
    await write(firstValue);
    const effective = await game.getNextEthBidPrice();
    if (effective !== target && effective > 0n) {
        const corrected = (firstValue * target) / effective;
        await write(corrected);
        console.log(
            `auction is mid-decline: calibrated the backing value to ${corrected} ` +
            `(effective price was ${hre.ethers.formatEther(effective)} ETH after the first write)`,
        );
        console.log(
            "NOTE: the auction keeps declining, so the effective price drifts " +
            "below the target as chain time advances (exact at calibration time).",
        );
    }
}

async function main() {
    if (!CADDR) {
        throw new Error("CADDR env var is required (game proxy address).");
    }
    const target = hre.ethers.parseEther(process.env.BID_PRICE_ETH || "1");
    const provider = hre.ethers.provider;
    const game = new hre.ethers.Contract(CADDR, GAME_ABI, provider);

    if (await provider.getCode(CADDR) === "0x") {
        throw new Error(
            `no contract code at ${CADDR} — wrong CADDR for this chain? ` +
            "(the V4-upgrade rehearsal deploys the game proxy at " +
            "0x9Fc5015413a62cAD539Fd0b82b6681F92612a627)",
        );
    }

    const roundNum = await game.roundNum();
    // V4 replaced the lastBidderAddress storage getter with the
    // getLastBidderAddress() view; fall back for V3- chains.
    let lastBidder;
    try {
        lastBidder = await game.getLastBidderAddress();
    } catch {
        lastBidder = await game.lastBidderAddress();
    }
    const hasBids = lastBidder !== hre.ethers.ZeroAddress;
    const before = await game.getNextEthBidPrice();
    console.log(`round=${roundNum} hasBids=${hasBids}`);
    console.log(`current next ETH bid price = ${hre.ethers.formatEther(before)} ETH`);
    console.log(`target  next ETH bid price = ${hre.ethers.formatEther(target)} ETH`);

    if (hasBids) {
        // Mid-round: the getter returns nextEthBidPrice verbatim (all versions).
        const slot = await findSlot(provider, game, "nextEthBidPrice");
        console.log(`nextEthBidPrice storage slot = ${slot}`);
        await writeSlot(provider, slot, target);
    } else {
        // No bids yet: the price is a Dutch auction declining from the opening
        // price. What backs the opening price depends on the game version.
        let prevFirstBid = null;
        if (roundNum > 0n) {
            try {
                prevFirstBid = await game.getBidInfoAt(roundNum - 1n, 0n); // V4+ only
            } catch {
                prevFirstBid = null;
            }
        }
        if (prevFirstBid !== null) {
            // V4+: opening price = previous round's first-bid raffle weight
            // times the opening-price multiplier (Comment-202503084).
            const weight = prevFirstBid.raffleCumulativeWeight;
            if (weight === 0n) {
                throw new Error(
                    `round ${roundNum - 1n} has a zero first-bid raffle weight ` +
                    "(played on V2-?); V4 cannot price the ETH Dutch auction from it " +
                    "(Comment-202612176) — complete one round on V3+/V4 first",
                );
            }
            const slot = await findPrevRoundFirstBidWeightSlot(
                provider, game, roundNum - 1n, prevFirstBid.bidderAddress, weight,
            );
            console.log(`roundStats[${roundNum - 1n}].bidsInfo[0].raffleCumulativeWeight slot = ${word(slot)}`);
            await calibrate(game, target, target / ETH_DUTCH_AUCTION_OPENING_PRICE_MULTIPLIER,
                (v) => writeSlot(provider, slot, v));
        } else {
            // V3-: the opening price is a storage variable; its getter name
            // depends on the build (mainnet V3 vs the refreshed V3 snapshot).
            let slot = null;
            for (const getterName of ["ethDutchAuctionBeginningBidPrice", "ethDutchAuctionOpeningPrice"]) {
                try {
                    slot = await findSlot(provider, game, getterName);
                    console.log(`${getterName} storage slot = ${slot}`);
                    break;
                } catch {
                    slot = null;
                }
            }
            if (slot === null) {
                throw new Error("no ETH Dutch auction opening-price getter answered (unknown game version?)");
            }
            await calibrate(game, target, target, (v) => writeSlot(provider, slot, v));
        }
    }

    const after = await game.getNextEthBidPrice();
    console.log(`new next ETH bid price = ${hre.ethers.formatEther(after)} ETH`);
}

main().then(() => process.exit(0)).catch((e) => { console.error(e); process.exit(1); });

"use strict";

// Places one ETH bid on the rehearsal game (post-upgrade smoke test).
// Uses the node's own first unlocked signer; no key material involved.
const hre = require("hardhat");

(async () => {
	const [signer_] = await hre.ethers.getSigners();
	const game_ = await hre.ethers.getContractAt("CosmicSignatureGameV4", "0x9Fc5015413a62cAD539Fd0b82b6681F92612a627", signer_);
	const price_ = await game_.getNextEthBidPrice();
	const tx_ = await game_.bidWithEth(-1n, "rehearsal bid on V4", 0n, { value: price_ * 12n / 10n });
	const receipt_ = await tx_.wait();
	// V4 retired the lastBidderAddress storage getter; the last bidder is
	// derived from the bid history via the getLastBidderAddress() view.
	console.log("Bid mined in block", receipt_.blockNumber, "round", (await game_.roundNum()).toString(), "lastBidder", await game_.getLastBidderAddress());
})().then(() => process.exit(0)).catch((error_) => { console.error(error_.message); process.exit(1); });

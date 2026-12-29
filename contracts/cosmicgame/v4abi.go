// V4 (in development) events-only ABI fragments.
//
// The Cosmic Signature V4 upgrade adds four events to the game proxy and a
// new non-upgradeable CosmicSignatureArtAuction contract. V4 is not deployed
// yet and its interfaces may still change, so — like the ChaosZero package —
// these hand-written, events-only fragments carry exactly what the ETL
// dispatches, extracted from the Cosmic-Signature repo's `V4` branch
// artifacts (solc 0.8.38). When V4 stabilizes and ships, fold the contracts
// into buildjson/combined.json and bindings.gen.go, and retire this file.
//
// The indexer package's topic tests pin every V4 topic-hash constant against
// these fragments, so an upstream event-signature change surfaces as a test
// failure here rather than as silently dropped events.
package cosmicgame

// GameV4GettersABI carries the V4-only view functions the backend probes:
// gamever, contractsync and the API contract-state cache all detect a V4
// deployment by chronoStartTimeStamp() answering, the contractsync drift
// audit compares the getters against indexed history, and the API
// contract-state cache reads the V4 replacements of getters the upgrade
// removed or renamed — chronoStartTimeStamp() merges the retired
// enduranceChampionStartTimeStamp/prevEnduranceChampionDuration pair,
// getLastBidderAddress() replaces the retired lastBidderAddress storage
// getter (now derived from the round's bid history), and the Dutch auction
// getters carry the V4 "opening/ending price" terminology. The art-auction
// entries (artAuctionOpeningBid/artAuction/chaosZeroMarket) belong to the
// retired art-auction V4 iteration; the drift audit still probes them and
// skips gracefully when absent, so they stay until V4 freezes.
const GameV4GettersABI = `[
{"type":"function","name":"artAuctionOpeningBid","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"uint256"}]},
{"type":"function","name":"artAuction","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"address"}]},
{"type":"function","name":"chaosZeroMarket","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"address"}]},
{"type":"function","name":"chronoStartTimeStamp","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"uint256"}]},
{"type":"function","name":"getLastBidderAddress","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"address"}]},
{"type":"function","name":"cstDutchAuctionOpeningPriceMinLimit","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"uint256"}]},
{"type":"function","name":"cstDutchAuctionOpeningPrice","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"uint256"}]},
{"type":"function","name":"ethDutchAuctionEndingPriceDivisor","stateMutability":"view","inputs":[],"outputs":[{"name":"","type":"uint256"}]}
]`

// GameV4ABI describes the events CosmicSignatureGameV4 adds on top of the
// V3 game ABI: the art-auction wiring announcements, the per-cycle ChaosZero
// market funding record, and the V4 variants of events whose signatures the
// upgrade changed — MainPrizeClaimed gains bidCstRewardAmount (the last
// bidder's accrued bid CST reward, minted on claim since commit a0e0ce60),
// and the two renamed admin setting events carry the V4 "opening/ending
// price" terminology (their V3-era shapes stay registered for history).
const GameV4ABI = `[
{"type":"event","name":"MainPrizeClaimed","anonymous":false,"inputs":[
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"beneficiaryAddress","type":"address","indexed":true},
	{"name":"ethPrizeAmount","type":"uint256","indexed":false},
	{"name":"cstPrizeAmount","type":"uint256","indexed":false},
	{"name":"bidCstRewardAmount","type":"uint256","indexed":false},
	{"name":"prizeFirstCosmicSignatureNftId","type":"uint256","indexed":true},
	{"name":"prizeNumCosmicSignatureNfts","type":"uint256","indexed":false},
	{"name":"timeoutTimeToWithdrawSecondaryPrizes","type":"uint256","indexed":false}]},
{"type":"event","name":"EthDutchAuctionEndingPriceDivisorChanged","anonymous":false,"inputs":[
	{"name":"newValue","type":"uint256","indexed":false}]},
{"type":"event","name":"CstDutchAuctionOpeningPriceMinLimitChanged","anonymous":false,"inputs":[
	{"name":"newValue","type":"uint256","indexed":false}]},
{"type":"event","name":"ArtAuctionConfigured","anonymous":false,"inputs":[
	{"name":"artAuctionAddress","type":"address","indexed":true}]},
{"type":"event","name":"ArtAuctionNftsMinted","anonymous":false,"inputs":[
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"artAuctionAddress","type":"address","indexed":true},
	{"name":"firstNftId","type":"uint256","indexed":true},
	{"name":"numNfts","type":"uint256","indexed":false}]},
{"type":"event","name":"ArtAuctionOpeningBidChanged","anonymous":false,"inputs":[
	{"name":"openingBid","type":"uint256","indexed":false}]},
{"type":"event","name":"ChaosZeroCycleFunded","anonymous":false,"inputs":[
	{"name":"market","type":"address","indexed":true},
	{"name":"cycle","type":"uint256","indexed":true},
	{"name":"amount","type":"uint256","indexed":false},
	{"name":"cumulativeAmount","type":"uint256","indexed":false}]}
]`

// ArtAuctionABI describes every event of the non-upgradeable
// CosmicSignatureArtAuction contract (fully funded English auctions over the
// eight extra Cosmic Signature NFTs each V4 round mints into its custody).
const ArtAuctionABI = `[
{"type":"event","name":"AuctionBatchRegistered","anonymous":false,"inputs":[
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"firstNftId","type":"uint256","indexed":true},
	{"name":"count","type":"uint256","indexed":false},
	{"name":"eligibleAt","type":"uint256","indexed":false},
	{"name":"openingBid","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionBidPlaced","anonymous":false,"inputs":[
	{"name":"nftId","type":"uint256","indexed":true},
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"bidder","type":"address","indexed":true},
	{"name":"amount","type":"uint256","indexed":false},
	{"name":"ethPaid","type":"uint256","indexed":false},
	{"name":"endAt","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionNftDelivered","anonymous":false,"inputs":[
	{"name":"nftId","type":"uint256","indexed":true},
	{"name":"winner","type":"address","indexed":true},
	{"name":"recipient","type":"address","indexed":true}]},
{"type":"event","name":"AuctionProceedsForwarded","anonymous":false,"inputs":[
	{"name":"nftId","type":"uint256","indexed":true},
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"amount","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionRefundCredited","anonymous":false,"inputs":[
	{"name":"bidder","type":"address","indexed":true},
	{"name":"nftId","type":"uint256","indexed":true},
	{"name":"amount","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionRefundWithdrawn","anonymous":false,"inputs":[
	{"name":"bidder","type":"address","indexed":true},
	{"name":"recipient","type":"address","indexed":true},
	{"name":"amount","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionSettled","anonymous":false,"inputs":[
	{"name":"nftId","type":"uint256","indexed":true},
	{"name":"roundNum","type":"uint256","indexed":true},
	{"name":"winner","type":"address","indexed":true},
	{"name":"amount","type":"uint256","indexed":false}]},
{"type":"event","name":"AuctionSurplusForwarded","anonymous":false,"inputs":[
	{"name":"amount","type":"uint256","indexed":false}]}
]`

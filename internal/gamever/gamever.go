// Package gamever detects which version of the CosmicSignatureGame contract
// is deployed at an address.
//
// The game is a UUPS proxy upgraded in place (V1 -> V2 -> V3 -> V4), so
// tools that talk to it cannot assume a fixed ABI: the V2 upgrade changed
// the bidWithEth and bidWithCst signatures (a bidCstRewardAmountMinLimit
// argument was added), and the V3.1 upgrade renamed the bidderAddresses
// getter to bidsInfo.
//
// The primary detection reads the proxy's OpenZeppelin reinitializer counter
// from its ERC-7201 Initializable storage slot, which every upgrade sets to
// the game version number. When the client cannot read storage, probing
// version-specific view selectors decides instead:
//
//   - chronoStartTimeStamp() exists only on V4 (it merged the V3
//     endurance-anchor getter pair).
//   - cstBidPriceDeclineMultiplier() exists only on V3 and later (v3.1
//     decline-rate CST pricing).
//   - cstDutchAuctionDuration() exists on V2 and later (V2 replaced the V1
//     divisor-derived CST auction duration with a directly-set one).
//   - None of them exists on V1.
package gamever

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	cgcontracts "github.com/PredictionExplorer/augur-explorer/contracts/cosmicgame"
)

// Version is the major version of a deployed CosmicSignatureGame contract.
type Version int

const (
	V1 Version = 1
	V2 Version = 2
	V3 Version = 3
	// V4 is in development: named by the reinitializer counter, or — on the
	// selector-probing fallback — by chronoStartTimeStamp(), the V4-only
	// getter (probed through the hand-written GameV4GettersABI fragment
	// until V4 ships and gets generated bindings).
	V4 Version = 4
)

func (v Version) String() string { return fmt.Sprintf("V%d", int(v)) }

// BidsTakeMinLimit reports whether bidWithEth/bidWithCst take the trailing
// bidCstRewardAmountMinLimit argument (V2 and later).
func (v Version) BidsTakeMinLimit() bool { return v >= V2 }

// initializableStorageSlot is the ERC-7201 slot of OpenZeppelin v5's
// Initializable storage ("openzeppelin.storage.Initializable"). Every game
// upgrade runs reinitializer(COSMIC_SIGNATURE_GAME_VERSION_NUMBER), which
// stores the version in this slot's low uint64, so reading it names the
// deployed version exactly — V3 and V4 expose no distinguishing selector
// otherwise (verified: the mainnet proxy reads 3, a local V4 proxy reads 4).
var initializableStorageSlot = common.HexToHash(
	"0xf0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a00")

// StorageReader is the eth_getStorageAt capability of ethclient.Client.
type StorageReader interface {
	StorageAt(ctx context.Context, account common.Address, key common.Hash, blockNumber *big.Int) ([]byte, error)
}

// versionFromStorage reads the proxy's OpenZeppelin initialized-version
// counter. The second result is false when the read fails or the slot is
// empty (a pre-OZ5 layout or no contract), in which case selector probing
// decides.
func versionFromStorage(copts *bind.CallOpts, gameAddr common.Address, reader StorageReader) (Version, bool) {
	ctx := context.Background()
	var blockNumber *big.Int
	if copts != nil {
		if copts.Context != nil {
			ctx = copts.Context
		}
		blockNumber = copts.BlockNumber
	}
	word, err := reader.StorageAt(ctx, gameAddr, initializableStorageSlot, blockNumber)
	if err != nil || len(word) != 32 {
		return 0, false
	}
	version := new(big.Int).SetBytes(word[24:]).Uint64()
	if version == 0 || version > 255 {
		return 0, false
	}
	return Version(version), true // #nosec G115 -- bounded to [1, 255] above
}

// Detect names the game version deployed at gameAddr. When the client can
// read storage (ethclient.Client can), the proxy's reinitializer counter
// answers directly. Otherwise version-specific selectors are probed: a probe
// that reverts (unrecognized selector) means the getter is absent from that
// deployment. When neither V3 nor V2 getters answer, lastBidderAddress() —
// present and stateless on every version — is used as a sanity check that a
// game contract is deployed at all, so RPC failures and wrong addresses
// surface as errors instead of being misreported as V1.
//
// The selector fallback tells V4 from V3 by chronoStartTimeStamp(), the
// V4-only getter that merged the endurance-anchor pair (the art-auction
// getters the earlier V4 iteration exposed are gone from the contracts).
func Detect(copts *bind.CallOpts, gameAddr common.Address, client bind.ContractCaller) (Version, error) {
	if reader, ok := client.(StorageReader); ok {
		if version, ok := versionFromStorage(copts, gameAddr, reader); ok {
			return version, nil
		}
	}
	if probeV4(copts, gameAddr, client) {
		return V4, nil
	}
	v3, err := cgcontracts.NewCosmicSignatureGameV3Caller(gameAddr, client)
	if err != nil {
		return 0, fmt.Errorf("instantiating V3 caller: %w", err)
	}
	if _, err := v3.CstBidPriceDeclineMultiplier(copts); err == nil {
		return V3, nil
	}
	if _, err := v3.CstDutchAuctionDuration(copts); err == nil {
		return V2, nil
	}
	v1, err := cgcontracts.NewCosmicSignatureGameCaller(gameAddr, client)
	if err != nil {
		return 0, fmt.Errorf("instantiating game caller: %w", err)
	}
	if _, err := v1.LastBidderAddress(copts); err != nil {
		return 0, fmt.Errorf("no CosmicSignatureGame found at %s (lastBidderAddress() failed: %w)", gameAddr, err)
	}
	return V1, nil
}

// v4GettersABI is the parsed hand-written V4 getters fragment; V4 has no
// generated bindings yet (the contracts are still in development).
var v4GettersABI = func() abi.ABI {
	parsed, err := abi.JSON(strings.NewReader(cgcontracts.GameV4GettersABI))
	if err != nil {
		panic(fmt.Sprintf("parsing GameV4GettersABI: %v", err))
	}
	return parsed
}()

// probeV4 reports whether the V4-only chronoStartTimeStamp() getter answers
// at gameAddr (V4 merged the enduranceChampionStartTimeStamp/
// prevEnduranceChampionDuration pair into it; V3- has no such selector).
// A revert (unrecognized selector) means the deployment is V3 or older.
func probeV4(copts *bind.CallOpts, gameAddr common.Address, client bind.ContractCaller) bool {
	bound := bind.NewBoundContract(gameAddr, v4GettersABI, client, nil, nil)
	var out []any
	return bound.Call(copts, &out, "chronoStartTimeStamp") == nil
}

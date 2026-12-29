package cosmicgame

import (
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

var (
	gameV4GettersParseOnce sync.Once
	gameV4GettersParsed    abi.ABI
	gameV4GettersParseErr  error
)

// V4Getters binds the GameV4GettersABI fragment to a game proxy so callers
// outside the indexer/API internals (cgctl, autobid) can read the getters V4
// renamed or replaced. On pre-V4 deployments every call reverts, which the
// *AnyVersion helpers below use to fall back to the V1-V3 getter.
type V4Getters struct {
	bound *bind.BoundContract
}

// NewV4Getters binds the V4-only getter fragment to gameAddr.
func NewV4Getters(gameAddr common.Address, caller bind.ContractCaller) (*V4Getters, error) {
	gameV4GettersParseOnce.Do(func() {
		gameV4GettersParsed, gameV4GettersParseErr = abi.JSON(strings.NewReader(GameV4GettersABI))
	})
	if gameV4GettersParseErr != nil {
		return nil, gameV4GettersParseErr
	}
	return &V4Getters{bound: bind.NewBoundContract(gameAddr, gameV4GettersParsed, caller, nil, nil)}, nil
}

func (g *V4Getters) callAddress(opts *bind.CallOpts, method string) (common.Address, error) {
	var out []interface{}
	if err := g.bound.Call(opts, &out, method); err != nil {
		return common.Address{}, err
	}
	return *abi.ConvertType(out[0], new(common.Address)).(*common.Address), nil
}

func (g *V4Getters) callBig(opts *bind.CallOpts, method string) (*big.Int, error) {
	var out []interface{}
	if err := g.bound.Call(opts, &out, method); err != nil {
		return nil, err
	}
	return abi.ConvertType(out[0], new(big.Int)).(*big.Int), nil
}

// GetLastBidderAddress reads the V4 view that replaced the retired
// lastBidderAddress storage getter.
func (g *V4Getters) GetLastBidderAddress(opts *bind.CallOpts) (common.Address, error) {
	return g.callAddress(opts, "getLastBidderAddress")
}

// ChronoStartTimeStamp reads the V4 anchor that merged the retired
// enduranceChampionStartTimeStamp/prevEnduranceChampionDuration pair
// (chronoStart == old start + old previous duration).
func (g *V4Getters) ChronoStartTimeStamp(opts *bind.CallOpts) (*big.Int, error) {
	return g.callBig(opts, "chronoStartTimeStamp")
}

// EthDutchAuctionEndingPriceDivisor reads the V4 rename of
// ethDutchAuctionEndingBidPriceDivisor.
func (g *V4Getters) EthDutchAuctionEndingPriceDivisor(opts *bind.CallOpts) (*big.Int, error) {
	return g.callBig(opts, "ethDutchAuctionEndingPriceDivisor")
}

// CstDutchAuctionOpeningPrice reads the V4 rename of
// cstDutchAuctionBeginningBidPrice.
func (g *V4Getters) CstDutchAuctionOpeningPrice(opts *bind.CallOpts) (*big.Int, error) {
	return g.callBig(opts, "cstDutchAuctionOpeningPrice")
}

// CstDutchAuctionOpeningPriceMinLimit reads the V4 rename of
// cstDutchAuctionBeginningBidPriceMinLimit.
func (g *V4Getters) CstDutchAuctionOpeningPriceMinLimit(opts *bind.CallOpts) (*big.Int, error) {
	return g.callBig(opts, "cstDutchAuctionOpeningPriceMinLimit")
}

// LastBidderAddressAnyVersion returns the current round's last bidder on any
// game version: it tries V4's getLastBidderAddress() view first (v4 may be
// nil to skip) and falls back to the V1-V3 lastBidderAddress storage getter.
func LastBidderAddressAnyVersion(opts *bind.CallOpts, game *CosmicSignatureGame, v4 *V4Getters) (common.Address, error) {
	if v4 != nil {
		if addr, err := v4.GetLastBidderAddress(opts); err == nil {
			return addr, nil
		}
	}
	return game.LastBidderAddress(opts)
}

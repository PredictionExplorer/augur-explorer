package contractstate

import (
	"fmt"
	"math/big"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	ethcommon "github.com/ethereum/go-ethereum/common"

	cg "github.com/PredictionExplorer/augur-explorer/contracts/cosmicgame"
)

// The V4 upgrade retired several V3 getters the live cache depends on:
// enduranceChampionStartTimeStamp()/prevEnduranceChampionDuration() merged
// into chronoStartTimeStamp(), the lastBidderAddress storage getter became
// the getLastBidderAddress() view, and
// cstDutchAuctionBeginningBidPriceMinLimit() was renamed to
// cstDutchAuctionOpeningPriceMinLimit(). V4 has no generated bindings yet,
// so those reads go through the hand-written GameV4GettersABI fragment,
// parsed once per process.
var (
	gameV4GettersOnce   sync.Once
	gameV4GettersParsed abi.ABI
)

func parsedGameV4GettersABI() abi.ABI {
	gameV4GettersOnce.Do(func() {
		parsed, err := abi.JSON(strings.NewReader(cg.GameV4GettersABI))
		if err != nil {
			// The fragment is a compile-time constant; a parse failure is a
			// programming error, not a runtime condition.
			panic(fmt.Sprintf("parsing GameV4GettersABI: %v", err))
		}
		gameV4GettersParsed = parsed
	})
	return gameV4GettersParsed
}

// gameV4Reader is a minimal caller for the V4-only view functions above.
type gameV4Reader struct {
	bound *bind.BoundContract
}

func (s *State) gameV4Reader() gameV4Reader {
	return gameV4Reader{
		bound: bind.NewBoundContract(
			s.addrs.CosmicGame, parsedGameV4GettersABI(), s.client, nil, nil,
		),
	}
}

// chronoStartTimeStamp is the V4 merge of the retired
// enduranceChampionStartTimeStamp + prevEnduranceChampionDuration pair: the
// contract maintains chronoStartTimeStamp == old start + old prev duration.
// Being a plain V4 storage getter it doubles as the V4 presence probe.
func (r gameV4Reader) chronoStartTimeStamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []any
	if err := r.bound.Call(opts, &out, "chronoStartTimeStamp"); err != nil {
		return nil, err
	}
	return abi.ConvertType(out[0], new(big.Int)).(*big.Int), nil
}

// getLastBidderAddress replaces the retired lastBidderAddress storage
// getter; V4 derives the last bidder from the bid history.
func (r gameV4Reader) getLastBidderAddress(opts *bind.CallOpts) (ethcommon.Address, error) {
	var out []any
	if err := r.bound.Call(opts, &out, "getLastBidderAddress"); err != nil {
		return ethcommon.Address{}, err
	}
	return *abi.ConvertType(out[0], new(ethcommon.Address)).(*ethcommon.Address), nil
}

// cstDutchAuctionOpeningPriceMinLimit is the V4 rename of
// cstDutchAuctionBeginningBidPriceMinLimit (same storage slot, new
// selector).
func (r gameV4Reader) cstDutchAuctionOpeningPriceMinLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []any
	if err := r.bound.Call(opts, &out, "cstDutchAuctionOpeningPriceMinLimit"); err != nil {
		return nil, err
	}
	return abi.ConvertType(out[0], new(big.Int)).(*big.Int), nil
}

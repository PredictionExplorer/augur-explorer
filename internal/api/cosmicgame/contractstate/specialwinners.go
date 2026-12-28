package contractstate

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	ethcommon "github.com/ethereum/go-ethereum/common"

	cg "github.com/PredictionExplorer/augur-explorer/contracts/cosmicgame"
	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

// LiveSpecialWinners is the on-demand contract read behind the
// bid/current_special_winners route: the live endurance-champion and
// chrono-warrior standings at the latest block.
type LiveSpecialWinners struct {
	EnduranceChampionAddress        string
	EnduranceChampionDuration       int64
	EnduranceChampionStartTimeStamp int64
	PrevEnduranceChampionDuration   int64
	ChronoWarriorAddress            string
	ChronoWarriorDuration           int64
	ChronoWarriorIsLive             bool
	LastBidderAddress               string
	LastBidderLastBidTime           int64
	LastCstBidderAddress            string
	LastCstBidderLastBidTime        int64
	LastCstBidEventLogID            int64
	HasLastCstBidderLastBidTime     bool
	HasLastCstBidEventLogID         bool
	RoundNum                        int64
	SourceBlockNumber               uint64
	SourceBlockTimeStamp            int64
	Err                             error
}

// FetchLiveSpecialWinners performs the live special-winners reads against
// the latest block. Failures are reported in the Err field rather than a
// return value so the handler keeps its legacy single-error response shape.
// The reads are bounded by the same rpcReadTimeout as the background
// refresh loops: this is the one v1 handler that reaches RPC at request
// time, and it must not outlive its request budget on a wedged node.
func (s *State) FetchLiveSpecialWinners(ctx context.Context) LiveSpecialWinners {
	ctx, cancel := context.WithTimeout(ctx, s.rpcReadTimeout)
	defer cancel()

	var out LiveSpecialWinners

	header, err := s.client.HeaderByNumber(ctx, nil)
	if err != nil {
		out.Err = fmt.Errorf("failed to fetch latest block header: %w", err)
		return out
	}
	if header.Number == nil || !header.Number.IsInt64() || header.Number.Sign() < 0 ||
		header.Time > math.MaxInt64 {
		out.Err = errors.New("latest block header exceeds int64")
		return out
	}
	sourceBlockNumber := header.Number.Int64()
	out.SourceBlockNumber = uint64(sourceBlockNumber) // #nosec G115 -- checked above
	out.SourceBlockTimeStamp = int64(header.Time)     // #nosec G115 -- checked above

	contract, err := cg.NewCosmicSignatureGame(s.addrs.CosmicGame, s.client)
	if err != nil {
		out.Err = fmt.Errorf("failed to instantiate CosmicGame contract: %w", err)
		return out
	}

	copts := bind.CallOpts{Context: ctx, BlockNumber: header.Number}

	// V4 retired three of the getters below: the endurance-anchor pair
	// enduranceChampionStartTimeStamp()/prevEnduranceChampionDuration()
	// merged into chronoStartTimeStamp() (the contract maintains
	// chronoStartTimeStamp == old start + old prev duration), and the
	// lastBidderAddress storage getter became the getLastBidderAddress()
	// view. Under V4 the merged anchor is served in the existing
	// EnduranceChampionStartTimeStamp field with
	// PrevEnduranceChampionDuration pinned to 0, so consumers that sum the
	// pair keep the exact chrono-segment start without a wire change.
	v1Bind, v2Bind, v3Bind := s.bindLiveReaders()
	isV4 := s.resolveMechanicsVersion(v1Bind, v2Bind, v3Bind, &copts) == mechanicsV4
	var v4 gameV4Reader
	if isV4 {
		v4 = s.gameV4Reader()
	}

	var (
		champs struct {
			EnduranceChampionAddress  ethcommon.Address
			EnduranceChampionDuration *big.Int
			ChronoWarriorAddress      ethcommon.Address
			ChronoWarriorDuration     *big.Int
		}
		enduranceStartTs            *big.Int
		prevEnduranceDuration       *big.Int
		storedEnduranceChampionAddr ethcommon.Address
		storedEnduranceChampionDur  *big.Int
		lastBidder                  ethcommon.Address
		lastCstBidder               ethcommon.Address
		storedChronoWarriorDur      *big.Int
		lastBidderLastBidTime       *big.Int
		lastCstBidderLastBidTime    *big.Int
		roundNum                    *big.Int
	)

	var wg sync.WaitGroup
	var mu sync.Mutex
	recordErr := func(label string, err error) {
		if err == nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if out.Err == nil {
			out.Err = fmt.Errorf("%s: %w", label, err)
		}
	}

	wg.Add(9)
	go func() {
		defer wg.Done()
		result, err := contract.TryGetCurrentChampions(&copts)
		if err != nil {
			recordErr("TryGetCurrentChampions", err)
			return
		}
		mu.Lock()
		champs = result
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		if isV4 {
			val, err := v4.chronoStartTimeStamp(&copts)
			if err != nil {
				recordErr("ChronoStartTimeStamp", err)
				return
			}
			mu.Lock()
			enduranceStartTs = val
			mu.Unlock()
			return
		}
		val, err := contract.EnduranceChampionStartTimeStamp(&copts)
		if err != nil {
			recordErr("EnduranceChampionStartTimeStamp", err)
			return
		}
		mu.Lock()
		enduranceStartTs = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		if isV4 {
			// Folded into chronoStartTimeStamp on V4; keep the sum exact.
			mu.Lock()
			prevEnduranceDuration = big.NewInt(0)
			mu.Unlock()
			return
		}
		val, err := contract.PrevEnduranceChampionDuration(&copts)
		if err != nil {
			recordErr("PrevEnduranceChampionDuration", err)
			return
		}
		mu.Lock()
		prevEnduranceDuration = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		if isV4 {
			val, err := v4.getLastBidderAddress(&copts)
			if err != nil {
				recordErr("GetLastBidderAddress", err)
				return
			}
			mu.Lock()
			lastBidder = val
			mu.Unlock()
			return
		}
		val, err := contract.LastBidderAddress(&copts)
		if err != nil {
			recordErr("LastBidderAddress", err)
			return
		}
		mu.Lock()
		lastBidder = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		val, err := contract.LastCstBidderAddress(&copts)
		if err != nil {
			recordErr("LastCstBidderAddress", err)
			return
		}
		mu.Lock()
		lastCstBidder = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		val, err := contract.ChronoWarriorDuration(&copts)
		if err != nil {
			recordErr("ChronoWarriorDuration", err)
			return
		}
		mu.Lock()
		storedChronoWarriorDur = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		val, err := contract.EnduranceChampionAddress(&copts)
		if err != nil {
			recordErr("EnduranceChampionAddress", err)
			return
		}
		mu.Lock()
		storedEnduranceChampionAddr = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		val, err := contract.EnduranceChampionDuration(&copts)
		if err != nil {
			recordErr("EnduranceChampionDuration", err)
			return
		}
		mu.Lock()
		storedEnduranceChampionDur = val
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		val, err := contract.RoundNum(&copts)
		if err != nil {
			recordErr("RoundNum", err)
			return
		}
		mu.Lock()
		roundNum = val
		mu.Unlock()
	}()
	wg.Wait()

	if out.Err != nil {
		return out
	}
	if roundNum == nil || !roundNum.IsInt64() || roundNum.Sign() < 0 {
		out.Err = errors.New("RoundNum returned an invalid value")
		return out
	}
	out.RoundNum = roundNum.Int64()
	// The contract initializes chrono/endurance timing fields to
	// uint256(-1) ("not set"); timingInt64 maps that sentinel to -1, as the
	// legacy raw Int64() wrap did.
	enduranceDuration, enduranceOK := timingInt64(champs.EnduranceChampionDuration)
	chronoDuration, chronoOK := timingInt64(champs.ChronoWarriorDuration)
	enduranceStart, startOK := timingInt64(enduranceStartTs)
	previousEnduranceDuration, previousOK := timingInt64(prevEnduranceDuration)
	storedEnduranceDuration, storedEnduranceOK := timingInt64(storedEnduranceChampionDur)
	storedChronoDuration, storedChronoOK := timingInt64(storedChronoWarriorDur)
	if !enduranceOK || !chronoOK || !startOK || !previousOK ||
		!storedEnduranceOK || !storedChronoOK {
		out.Err = errors.New("special-winner timing exceeds int64")
		return out
	}

	out.EnduranceChampionAddress = champs.EnduranceChampionAddress.String()
	out.EnduranceChampionDuration = enduranceDuration
	out.ChronoWarriorAddress = champs.ChronoWarriorAddress.String()
	out.ChronoWarriorDuration = chronoDuration
	out.LastBidderAddress = lastBidder.String()
	out.LastCstBidderAddress = lastCstBidder.String()
	// The chrono-segment anchor (EnduranceChampionStartTimeStamp /
	// PrevEnduranceChampionDuration) and ChronoWarriorIsLive are computed
	// below, after the last bidder's lastBidTimeStamp is known, so the anchor
	// stays consistent with the LIVE champion from tryGetCurrentChampions().
	if out.RoundNum >= 0 {
		roundBig := big.NewInt(out.RoundNum)
		wg.Add(2)
		go func() {
			defer wg.Done()
			info, err := contract.BiddersInfo(&copts, roundBig, lastBidder)
			if err != nil {
				recordErr("BiddersInfo(lastBidder)", err)
				return
			}
			mu.Lock()
			lastBidderLastBidTime = info.LastBidTimeStamp
			mu.Unlock()
		}()
		go func() {
			defer wg.Done()
			if lastCstBidder == (ethcommon.Address{}) {
				return
			}
			info, err := contract.BiddersInfo(&copts, roundBig, lastCstBidder)
			if err != nil {
				recordErr("BiddersInfo(lastCstBidder)", err)
				return
			}
			mu.Lock()
			lastCstBidderLastBidTime = info.LastBidTimeStamp
			mu.Unlock()
		}()
		wg.Wait()

		if out.Err != nil {
			return out
		}

		lastBidTime, lastBidTimeOK := nonNegativeInt64(lastBidderLastBidTime)
		if lastBidderLastBidTime != nil && !lastBidTimeOK {
			out.Err = errors.New("last-bidder timestamp exceeds int64")
			return out
		}
		if lastBidderLastBidTime != nil {
			out.LastBidderLastBidTime = lastBidTime
		}
		lastCSTBidTime, lastCSTBidTimeOK := nonNegativeInt64(lastCstBidderLastBidTime)
		if lastCstBidderLastBidTime != nil && !lastCSTBidTimeOK {
			out.Err = errors.New("last-CST-bidder timestamp exceeds int64")
			return out
		}
		if lastCstBidderLastBidTime != nil {
			out.LastCstBidderLastBidTime = lastCSTBidTime
			out.HasLastCstBidderLastBidTime = true
		}

		// Derive the LIVE endurance-champion anchor consistently with
		// tryGetCurrentChampions(). When the current last bidder has overtaken
		// the stored endurance record, the contract recomputes the champion
		// in-memory, but the enduranceChampionStartTimeStamp() and
		// prevEnduranceChampionDuration() storage getters still return the OLD
		// (stale) anchor. Mixing the live champion with that stale anchor
		// produced a wrong Chrono-Warrior "record-growing segment" and
		// "is live" status.
		liveEnduranceStart := enduranceStart
		livePrevDuration := previousEnduranceDuration
		if lastBidder != (ethcommon.Address{}) && lastBidderLastBidTime != nil {
			lastBidDuration := out.SourceBlockTimeStamp - lastBidTime
			if storedEnduranceChampionAddr == (ethcommon.Address{}) {
				// No champion recorded yet: the last bidder is the (live)
				// endurance champion.
				liveEnduranceStart = lastBidTime
			} else if lastBidDuration > storedEnduranceDuration {
				// Last bidder overtook the stored record: champion start/prev
				// are recomputed live.
				livePrevDuration = storedEnduranceDuration
				liveEnduranceStart = lastBidTime
			}
		}
		out.EnduranceChampionStartTimeStamp = liveEnduranceStart
		out.PrevEnduranceChampionDuration = livePrevDuration

		// Overflow is only possible when both operands are positive; the -1
		// "not set" sentinel makes the sum smaller, never larger.
		if livePrevDuration > 0 && liveEnduranceStart > math.MaxInt64-livePrevDuration {
			out.Err = errors.New("chrono-warrior segment timestamp overflows int64")
			return out
		}
		chronoSegmentStart := liveEnduranceStart + livePrevDuration
		currentChronoSegmentDuration := out.SourceBlockTimeStamp - chronoSegmentStart
		out.ChronoWarriorIsLive = currentChronoSegmentDuration > storedChronoDuration

		if lastCstBidder != (ethcommon.Address{}) {
			// Any error, including ErrNotFound, leaves the field unset,
			// matching the legacy (id, ok) behavior; real DB failures are
			// logged so they are not silently absorbed.
			evtlogID, err := s.db.LastCstBidEvtlogForBidderAtBlock(
				ctx,
				out.RoundNum,
				lastCstBidder.String(),
				sourceBlockNumber,
			)
			switch {
			case err == nil:
				out.LastCstBidEventLogID = evtlogID
				out.HasLastCstBidEventLogID = true
			case !errors.Is(err, store.ErrNotFound):
				s.logger.Error(fmt.Sprintf("state refresh: last CST bid lookup: %v", err))
			}
		}
	}

	return out
}

func (s *State) refreshSpecialWinners(ctx context.Context) {
	s.specialWinnersRefreshMu.Lock()
	defer s.specialWinnersRefreshMu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, s.rpcReadTimeout)
	defer cancel()

	current := s.FetchLiveSpecialWinners(ctx)
	if current.Err != nil {
		s.logf("Error refreshing live special winners: %v\n", current.Err)
		s.mu.Lock()
		s.snap.SpecialWinnersReady = false
		s.mu.Unlock()
		return
	}
	current.Err = nil
	s.mu.Lock()
	s.snap.SpecialWinners = current
	s.snap.SpecialWinnersReady = true
	s.mu.Unlock()
}

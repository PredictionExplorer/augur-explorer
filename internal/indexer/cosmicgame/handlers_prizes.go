// Prize events: main prize claims, raffle ETH/NFT prizes, endurance champion,
// chrono warrior and last-CST-bidder prizes, PrizesWallet ETH deposits/withdrawals,
// and the fund/ERC20 transfer-failure diagnostics.

package cosmicgame

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	cgc "github.com/PredictionExplorer/augur-explorer/contracts/cosmicgame"
	cgmodel "github.com/PredictionExplorer/augur-explorer/internal/model/cosmicgame"
	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

func (h *Handlers) decodeMainPrizeClaimed(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGPrizeClaimEvent, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameMainPrizeClaimed
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "MainPrizeClaimed", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGPrizeClaimEvent{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.RoundNum = lg.Topics[1].Big().Int64()
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Amount = ethEvt.EthPrizeAmount.String()
	evt.CstAmount = ethEvt.CstPrizeAmount.String()
	evt.TokenId = lg.Topics[3].Big().Int64()
	evt.NumCSNfts = 1
	evt.Timeout = ethEvt.TimeoutTimeToWithdrawSecondaryPrizes.Int64()
	return evt, nil
}

func (h *Handlers) decodeMainPrizeClaimedV3(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGPrizeClaimEvent, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameV3MainPrizeClaimed
	if err := h.gameV3ABI.UnpackIntoInterface(&ethEvt, "MainPrizeClaimed", lg.Data); err != nil {
		return nil, err
	}
	if ethEvt.PrizeNumCosmicSignatureNfts == nil ||
		!ethEvt.PrizeNumCosmicSignatureNfts.IsInt64() ||
		ethEvt.PrizeNumCosmicSignatureNfts.Sign() <= 0 {
		return nil, fmt.Errorf("invalid V3 main-prize NFT count %v", ethEvt.PrizeNumCosmicSignatureNfts)
	}
	roundNum := lg.Topics[1].Big()
	firstTokenID := lg.Topics[3].Big()
	timeout := ethEvt.TimeoutTimeToWithdrawSecondaryPrizes
	if !roundNum.IsInt64() || roundNum.Sign() < 0 ||
		!firstTokenID.IsInt64() || firstTokenID.Sign() < 0 ||
		timeout == nil || !timeout.IsInt64() || timeout.Sign() < 0 {
		return nil, errors.New("V3 main-prize integer exceeds int64")
	}
	numNFTs := ethEvt.PrizeNumCosmicSignatureNfts.Int64()
	if firstTokenID.Int64() > math.MaxInt64-(numNFTs-1) {
		return nil, errors.New("V3 main-prize NFT range exceeds int64")
	}

	return &cgmodel.CGPrizeClaimEvent{
		EvtId:        elog.EvtID,
		BlockNum:     elog.BlockNum,
		TimeStamp:    elog.TimeStamp,
		TxId:         elog.TxID,
		ContractAddr: lg.Address.String(),
		RoundNum:     roundNum.Int64(),
		TokenId:      firstTokenID.Int64(),
		NumCSNfts:    numNFTs,
		WinnerAddr:   ethcommon.BytesToAddress(lg.Topics[2][12:]).String(),
		Timeout:      timeout.Int64(),
		Amount:       ethEvt.EthPrizeAmount.String(),
		CstAmount:    ethEvt.CstPrizeAmount.String(),
	}, nil
}

// decodeMainPrizeClaimedV4 decodes the V4 shape of MainPrizeClaimed, which
// inserts bidCstRewardAmount (the last bidder's accrued bid CST reward,
// minted inside claimMainPrize) after cstPrizeAmount and therefore carries
// its own topic. Everything else matches the V3 shape.
func (h *Handlers) decodeMainPrizeClaimedV4(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGPrizeClaimEvent, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var raw struct {
		EthPrizeAmount                       *big.Int
		CstPrizeAmount                       *big.Int
		BidCstRewardAmount                   *big.Int
		PrizeNumCosmicSignatureNfts          *big.Int
		TimeoutTimeToWithdrawSecondaryPrizes *big.Int
	}
	if err := h.gameV4ABI.UnpackIntoInterface(&raw, "MainPrizeClaimed", lg.Data); err != nil {
		return nil, err
	}
	if raw.PrizeNumCosmicSignatureNfts == nil ||
		!raw.PrizeNumCosmicSignatureNfts.IsInt64() ||
		raw.PrizeNumCosmicSignatureNfts.Sign() <= 0 {
		return nil, fmt.Errorf("invalid V4 main-prize NFT count %v", raw.PrizeNumCosmicSignatureNfts)
	}
	roundNum := lg.Topics[1].Big()
	firstTokenID := lg.Topics[3].Big()
	timeout := raw.TimeoutTimeToWithdrawSecondaryPrizes
	if !roundNum.IsInt64() || roundNum.Sign() < 0 ||
		!firstTokenID.IsInt64() || firstTokenID.Sign() < 0 ||
		timeout == nil || !timeout.IsInt64() || timeout.Sign() < 0 {
		return nil, errors.New("V4 main-prize integer exceeds int64")
	}
	numNFTs := raw.PrizeNumCosmicSignatureNfts.Int64()
	if firstTokenID.Int64() > math.MaxInt64-(numNFTs-1) {
		return nil, errors.New("V4 main-prize NFT range exceeds int64")
	}

	return &cgmodel.CGPrizeClaimEvent{
		EvtId:        elog.EvtID,
		BlockNum:     elog.BlockNum,
		TimeStamp:    elog.TimeStamp,
		TxId:         elog.TxID,
		ContractAddr: lg.Address.String(),
		RoundNum:     roundNum.Int64(),
		TokenId:      firstTokenID.Int64(),
		NumCSNfts:    numNFTs,
		WinnerAddr:   ethcommon.BytesToAddress(lg.Topics[2][12:]).String(),
		Timeout:      timeout.Int64(),
		Amount:       raw.EthPrizeAmount.String(),
		CstAmount:    raw.CstPrizeAmount.String(),
		BidCstReward: raw.BidCstRewardAmount.String(),
	}, nil
}

func (h *Handlers) storeMainPrizeClaimed(ctx context.Context, evt *cgmodel.CGPrizeClaimEvent) error {
	h.log.Info("MainPrizeClaimed",
		"evt_id", evt.EvtId, "round", evt.RoundNum, "winner", evt.WinnerAddr,
		"amount", evt.Amount, "cst_amount", evt.CstAmount, "token_id", evt.TokenId,
		"num_cs_nfts", evt.NumCSNfts, "withdraw_timeout", evt.Timeout)

	if err := h.repo.DeletePrizeClaim(ctx, evt.EvtId); err != nil {
		return err
	}
	if err := h.repo.InsertPrizeClaim(ctx, evt); err != nil {
		return err
	}
	// The CharityWallet DonationReceived log of a claimMainPrize() transaction
	// precedes MainPrizeClaimed, so storeDonationReceived recorded it with
	// round_num=-1; resolve it now that the round is known.
	return h.repo.ResolveDonationRoundsForTx(ctx, evt.TxId, evt.RoundNum)
}

func (h *Handlers) storeMainPrizeClaimedV3(ctx context.Context, evt *cgmodel.CGPrizeClaimEvent) error {
	if err := h.storeMainPrizeClaimed(ctx, evt); err != nil {
		return err
	}
	_, err := h.captureChampionDurations(ctx, evt.RoundNum, evt.BlockNum, evt.TimeStamp)
	return err
}

func (h *Handlers) decodePrizesEthReceived(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGPrizesEthDeposit, error) {
	if err := requireTopics(lg, 3); err != nil {
		return nil, err
	}
	var ethEvt cgc.IPrizesWalletEthReceived
	if err := h.prizesWalletABI.UnpackIntoInterface(&ethEvt, "EthReceived", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGPrizesEthDeposit{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.Round = lg.Topics[1].Big().Int64()
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.WinnerIndex = ethEvt.PrizeWinnerIndex.Int64()
	evt.Amount = ethEvt.Amount.String()
	return evt, nil
}

func (h *Handlers) storePrizesEthReceived(ctx context.Context, evt *cgmodel.CGPrizesEthDeposit) error {
	h.log.Info("Prizes EthReceived",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"winner_index", evt.WinnerIndex, "amount", evt.Amount)

	if err := h.repo.DeletePrizeDeposit(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertPrizeDeposit(ctx, evt)
}

func (h *Handlers) decodePrizesEthWithdrawn(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGPrizesEthWithdrawal, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.IPrizesWalletEthWithdrawn
	if err := h.prizesWalletABI.UnpackIntoInterface(&ethEvt, "EthWithdrawn", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGPrizesEthWithdrawal{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.Round = lg.Topics[1].Big().Int64()
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.BeneficiaryAddr = ethcommon.BytesToAddress(lg.Topics[3][12:]).String()
	evt.Amount = ethEvt.Amount.String()
	return evt, nil
}

func (h *Handlers) storePrizesEthWithdrawn(ctx context.Context, evt *cgmodel.CGPrizesEthWithdrawal) error {
	h.log.Info("Prizes EthWithdrawn",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"beneficiary", evt.BeneficiaryAddr, "amount", evt.Amount)

	if err := h.repo.DeletePrizeWithdrawal(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertPrizeWithdrawal(ctx, evt)
}

func (h *Handlers) decodeRaffleWinnerPrizePaid(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGRaffleNFTWinner, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameRaffleWinnerPrizePaid
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "RaffleWinnerPrizePaid", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGRaffleNFTWinner{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Round = lg.Topics[1].Big().Int64()
	evt.TokenId = lg.Topics[3].Big().Int64()
	evt.WinnerIndex = ethEvt.WinnerIndex.Int64()
	evt.CstAmount = ethEvt.CstPrizeAmount.String()
	evt.IsRandomWalk = ethEvt.WinnerIsRandomWalkNftStaker
	evt.IsStaker = evt.IsRandomWalk
	return evt, nil
}

func (h *Handlers) storeRaffleWinnerPrizePaid(ctx context.Context, evt *cgmodel.CGRaffleNFTWinner) error {
	h.log.Info("RaffleWinnerPrizePaid",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"token_id", evt.TokenId, "winner_index", evt.WinnerIndex,
		"cst_amount", evt.CstAmount, "is_staker", evt.IsStaker)

	if err := h.repo.DeleteRaffleNFTWinner(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertRaffleNFTWinner(ctx, evt)
}

func (h *Handlers) decodeRaffleEthAllocated(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGRaffleETHWinner, error) {
	if err := requireTopics(lg, 3); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameRaffleWinnerBidderEthPrizeAllocated
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "RaffleWinnerBidderEthPrizeAllocated", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGRaffleETHWinner{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Round = lg.Topics[1].Big().Int64()
	evt.WinnerIndex = ethEvt.WinnerIndex.Int64()
	evt.Amount = ethEvt.EthPrizeAmount.String()
	return evt, nil
}

func (h *Handlers) storeRaffleEthAllocated(ctx context.Context, evt *cgmodel.CGRaffleETHWinner) error {
	h.log.Info("RaffleWinnerBidderEthPrizeAllocated",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"winner_index", evt.WinnerIndex, "amount", evt.Amount)

	if err := h.repo.DeleteRaffleETHWinner(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertRaffleETHWinner(ctx, evt)
}

func (h *Handlers) decodeEnduranceChampionPrizePaid(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGEnduranceWinner, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.ICosmicSignatureGameEnduranceChampionPrizePaid
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "EnduranceChampionPrizePaid", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGEnduranceWinner{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Round = lg.Topics[1].Big().Int64()
	evt.Erc721TokenId = lg.Topics[3].Big().Int64()
	evt.Erc20Amount = ethEvt.CstPrizeAmount.String()
	return evt, nil
}

func (h *Handlers) storeEnduranceChampionPrizePaid(ctx context.Context, evt *cgmodel.CGEnduranceWinner) error {
	h.log.Info("EnduranceChampionPrizePaid",
		"evt_id", evt.EvtId, "round", evt.Round, "champion", evt.WinnerAddr,
		"erc721_token_id", evt.Erc721TokenId, "erc20_amount", evt.Erc20Amount)

	if err := h.repo.DeleteEnduranceWinner(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertEnduranceWinner(ctx, evt)
}

func (h *Handlers) decodeLastCstBidderPrizePaid(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGLastBidderWinner, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameLastCstBidderPrizePaid
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "LastCstBidderPrizePaid", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGLastBidderWinner{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Round = lg.Topics[1].Big().Int64()
	evt.Erc721TokenId = lg.Topics[3].Big().Int64()
	evt.Erc20Amount = ethEvt.CstPrizeAmount.String()
	return evt, nil
}

func (h *Handlers) storeLastCstBidderPrizePaid(ctx context.Context, evt *cgmodel.CGLastBidderWinner) error {
	h.log.Info("LastCstBidderPrizePaid",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"erc721_token_id", evt.Erc721TokenId, "erc20_amount", evt.Erc20Amount)

	if err := h.repo.DeleteLastCstBidderWinner(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertLastCstBidderWinner(ctx, evt)
}

func (h *Handlers) decodeChronoWarriorPrizePaid(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGChronoWarrior, error) {
	if err := requireTopics(lg, 4); err != nil {
		return nil, err
	}
	var ethEvt cgc.ICosmicSignatureGameChronoWarriorPrizePaid
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "ChronoWarriorPrizePaid", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGChronoWarrior{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.ContractAddr = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.WinnerAddr = ethcommon.BytesToAddress(lg.Topics[2][12:]).String()
	evt.Round = lg.Topics[1].Big().Int64()
	evt.WinnerIndex = ethEvt.WinnerIndex.Int64()
	evt.EthAmount = ethEvt.EthPrizeAmount.String()
	evt.CstAmount = ethEvt.CstPrizeAmount.String()
	evt.NftId = lg.Topics[3].Big().Int64()
	return evt, nil
}

func (h *Handlers) storeChronoWarriorPrizePaid(ctx context.Context, evt *cgmodel.CGChronoWarrior) error {
	h.log.Info("ChronoWarriorPrizePaid",
		"evt_id", evt.EvtId, "round", evt.Round, "winner", evt.WinnerAddr,
		"winner_index", evt.WinnerIndex, "eth_amount", evt.EthAmount,
		"cst_amount", evt.CstAmount, "nft_id", evt.NftId)

	if err := h.repo.DeleteChronoWarrior(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertChronoWarrior(ctx, evt)
}

// decodeArbitrumError handles ArbitrumError, emitted from
// ArbitrumHelpers.tryGet* when a precompile read that feeds the random-number
// seed fails (as it does on any non-Arbitrum chain). The seed then draws on
// fewer entropy sources, so the event is worth keeping even though nothing
// downstream consumes it.
func (h *Handlers) decodeArbitrumError(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGArbitrumError, error) {
	var ethEvt cgc.CosmicSignatureGameArbitrumError
	if err := h.gameABI.UnpackIntoInterface(&ethEvt, "ArbitrumError", lg.Data); err != nil {
		return nil, err
	}
	evt := &cgmodel.CGArbitrumError{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.Contract = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.ErrStr = ethEvt.ErrStr
	return evt, nil
}

func (h *Handlers) storeArbitrumError(ctx context.Context, evt *cgmodel.CGArbitrumError) error {
	h.log.Info("ArbitrumError", "evt_id", evt.EvtId, "err_str", evt.ErrStr)

	if err := h.repo.DeleteArbitrumError(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertArbitrumError(ctx, evt)
}

// decodeArbitrumCallFailed builds a decoder for one of the four V3.1
// parameterless ArbitrumHelpers failure events (which replaced the generic
// ArbitrumError(string)). The events carry no data, so the decoder just
// records the call name in the existing cg_arbitrum_error table, keeping the
// legacy message wording for continuity.
func (h *Handlers) decodeArbitrumCallFailed(errStr string) func(*types.Log, *store.EthereumEventLog) (*cgmodel.CGArbitrumError, error) {
	return func(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGArbitrumError, error) {
		evt := &cgmodel.CGArbitrumError{}
		evt.EvtId = elog.EvtID
		evt.BlockNum = elog.BlockNum
		evt.TxId = elog.TxID
		evt.Contract = lg.Address.String()
		evt.TimeStamp = elog.TimeStamp
		evt.ErrStr = errStr
		return evt, nil
	}
}

// decodeEthTransferToCharityFailed handles the V3.1
// EthTransferToCharityFailed(address indexed charityAddress, uint256 amount)
// event, which replaced the game's FundTransferFailed emission on the
// round-end charity donation path.
func (h *Handlers) decodeEthTransferToCharityFailed(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGEthToCharityFailed, error) {
	if err := requireTopics(lg, 2); err != nil {
		return nil, err
	}
	var ethEvt cgc.CosmicSignatureGameV3EthTransferToCharityFailed
	if err := h.gameV3ABI.UnpackIntoInterface(&ethEvt, "EthTransferToCharityFailed", lg.Data); err != nil {
		return nil, err
	}

	evt := &cgmodel.CGEthToCharityFailed{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.Contract = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.CharityAddress = ethcommon.BytesToAddress(lg.Topics[1][12:]).String()
	evt.Amount = ethEvt.Amount.String()
	return evt, nil
}

func (h *Handlers) storeEthTransferToCharityFailed(ctx context.Context, evt *cgmodel.CGEthToCharityFailed) error {
	h.log.Info("EthTransferToCharityFailed", "evt_id", evt.EvtId, "charity", evt.CharityAddress, "amount", evt.Amount)

	if err := h.repo.DeleteEthToCharityFailed(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertEthToCharityFailed(ctx, evt)
}

// decodeFundTransferFailed handles CosmicSignatureEvents.sol:
// FundTransferFailed(string errStr, address indexed destinationAddress,
// uint256 amount), emitted by the pre-V3.1 game on a failed charity donation
// and by the CST staking wallet when tryPerformMaintenance cannot forward its
// balance. The game ABI also declares a custom *error* of the same name and
// parameter list; abi.UnpackIntoInterface resolves the name to the error
// (whose inputs are all non-indexed), which shifted the decode by one word
// and stored the string length as the amount. Unpack against the event's
// non-indexed inputs explicitly.
func (h *Handlers) decodeFundTransferFailed(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGFundTransferFailed, error) {
	if err := requireTopics(lg, 2); err != nil {
		return nil, err
	}
	values, err := h.gameABI.Events["FundTransferFailed"].Inputs.NonIndexed().Unpack(lg.Data)
	if err != nil {
		return nil, err
	}
	if len(values) != 2 {
		return nil, fmt.Errorf("FundTransferFailed: %d data values, want 2", len(values))
	}
	errStr, ok1 := values[0].(string)
	amount, ok2 := values[1].(*big.Int)
	if !ok1 || !ok2 || amount == nil {
		return nil, fmt.Errorf("FundTransferFailed: unexpected value types %T, %T", values[0], values[1])
	}

	evt := &cgmodel.CGFundTransferFailed{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.Contract = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.Destination = ethcommon.BytesToAddress(lg.Topics[1][12:]).String()
	evt.Amount = amount.String()
	evt.ErrStr = errStr
	return evt, nil
}

func (h *Handlers) storeFundTransferFailed(ctx context.Context, evt *cgmodel.CGFundTransferFailed) error {
	h.log.Info("FundTransferFailed", "evt_id", evt.EvtId, "contract", evt.Contract,
		"destination", evt.Destination, "amount", evt.Amount, "err_str", evt.ErrStr)

	if err := h.repo.DeleteFundTransferFailed(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertFundTransferFailed(ctx, evt)
}

// decodeERC20TransferFailed handles ICosmicSignatureErrors.sol:
// ERC20TransferFailed(string errStr, address indexed destination, uint256
// amount), emitted by the game when a CST transfer cannot complete. The
// event is absent from every generated ABI, so the amount is decoded from
// the raw data words (see erc20TransferFailedAmount).
func (h *Handlers) decodeERC20TransferFailed(lg *types.Log, elog *store.EthereumEventLog) (*cgmodel.CGErc20TransferFailed, error) {
	if err := requireTopics(lg, 2); err != nil {
		return nil, err
	}
	amount, err := erc20TransferFailedAmount(lg.Data)
	if err != nil {
		return nil, err
	}

	evt := &cgmodel.CGErc20TransferFailed{}
	evt.EvtId = elog.EvtID
	evt.BlockNum = elog.BlockNum
	evt.TxId = elog.TxID
	evt.Contract = lg.Address.String()
	evt.TimeStamp = elog.TimeStamp
	evt.Destination = ethcommon.BytesToAddress(lg.Topics[1][12:]).String()
	evt.Amount = amount.String()
	return evt, nil
}

func (h *Handlers) storeERC20TransferFailed(ctx context.Context, evt *cgmodel.CGErc20TransferFailed) error {
	h.log.Info("ERC20TransferFailed", "evt_id", evt.EvtId, "destination", evt.Destination, "amount", evt.Amount)

	if err := h.repo.DeleteERC20TransferFailed(ctx, evt.EvtId); err != nil {
		return err
	}
	return h.repo.InsertERC20TransferFailed(ctx, evt)
}

package cosmicgame

import (
	"context"
	"errors"
	"strings"

	cgmodel "github.com/PredictionExplorer/augur-explorer/internal/model/cosmicgame"
	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

// ContractAddrs returns the CosmicGame contract address registry
// (cg_contracts, one row) plus the RandomWalk marketplace address.
// A database without the registry row yields store.ErrNotFound.
//
// The registry row records the prizes wallet configured at deployment and is
// never updated afterwards, so PrizesWalletAddr is overridden with the wallet
// named by the newest indexed PrizesWalletAddressChanged event when there is
// one. Without this, a wallet replacement leaves the dashboard naming a
// retired escrow, and the frontend checks ERC-20/NFT donation approvals
// against a spender the game no longer uses (its on-chain trust layer then
// refuses the approval outright). PrizesWalletAddrs stays chronological:
// deploy-time wallet first, then each wallet a change event introduced.
func (r *Repo) ContractAddrs(ctx context.Context) (cgmodel.ContractAddrs, error) {
	query := `SELECT
			cg.cosmic_game_addr,
			cg.cosmic_signature_addr,
			cg.cosmic_token_addr,
			cg.cosmic_dao_addr,
			cg.charity_wallet_addr,
			cg.prizes_wallet_addr,
			cg.random_walk_addr,
			cg.staking_wallet_cst_addr,
			cg.staking_wallet_rwalk_addr,
			cg.marketing_wallet_addr,
			COALESCE((SELECT marketplace_addr FROM rw_contracts LIMIT 1), '') AS marketplace_addr,
			cg.implementation_addr,
			COALESCE((SELECT a.addr FROM cg_art_auction_configured c
				JOIN address a ON a.address_id = c.art_auction_aid
				ORDER BY c.id DESC LIMIT 1), '') AS art_auction_addr
		FROM cg_contracts cg`
	var out cgmodel.ContractAddrs
	err := r.q(ctx).QueryRow(ctx, query).Scan(
		&out.CosmicGameAddr,
		&out.CosmicSignatureAddr,
		&out.CosmicTokenAddr,
		&out.CosmicDaoAddr,
		&out.CharityWalletAddr,
		&out.PrizesWalletAddr,
		&out.RandomWalkAddr,
		&out.StakingWalletCSTAddr,
		&out.StakingWalletRWalkAddr,
		&out.MarketingWalletAddr,
		&out.MarketplaceAddr,
		&out.ImplementationAddr,
		&out.ArtAuctionAddr,
	)
	if err != nil {
		return cgmodel.ContractAddrs{}, store.WrapError("cosmic game contract addrs", err)
	}
	historic, err := r.HistoricPrizesWallets(ctx)
	if err != nil {
		return cgmodel.ContractAddrs{}, err
	}
	deployWallet := out.PrizesWalletAddr
	current, err := r.latestPrizesWalletChange(ctx)
	if err != nil {
		return cgmodel.ContractAddrs{}, err
	}
	if current != "" {
		out.PrizesWalletAddr = current
	}
	out.PrizesWalletAddrs = append(out.PrizesWalletAddrs, deployWallet)
	for _, addr := range historic {
		if !strings.EqualFold(addr, deployWallet) {
			out.PrizesWalletAddrs = append(out.PrizesWalletAddrs, addr)
		}
	}
	return out, nil
}

// latestPrizesWalletChange returns the wallet named by the most recent
// indexed PrizesWalletAddressChanged event, or "" when the game still runs
// the wallet configured at deployment (no change event indexed yet).
func (r *Repo) latestPrizesWalletChange(ctx context.Context) (string, error) {
	var addr string
	err := r.q(ctx).QueryRow(ctx,
		"SELECT a.addr FROM cg_adm_prizes_wallet_addr w JOIN address a ON a.address_id = w.new_wallet_aid "+
			"ORDER BY w.block_num DESC, w.evtlog_id DESC LIMIT 1").Scan(&addr)
	if err != nil {
		wrapped := store.WrapError("latest prizes wallet change", err)
		if errors.Is(wrapped, store.ErrNotFound) {
			return "", nil
		}
		return "", wrapped
	}
	return addr, nil
}

// UpdateImplementationAddr points the contract registry (cg_contracts,
// one row) at the game implementation a proxy Upgraded event introduced.
// Without this the registry keeps the implementation recorded at deploy
// time forever; the ETL calls it from storeUpgraded so the row follows
// every upgrade (and a historical resync converges on the latest one).
func (r *Repo) UpdateImplementationAddr(ctx context.Context, addr string) error {
	_, err := r.q(ctx).Exec(ctx,
		"UPDATE cg_contracts SET implementation_addr = $1", addr)
	return store.WrapError("update cg_contracts implementation_addr", err)
}

// ProcessingStatus returns the ETL watermark (last processed event id and
// block number), lazily creating the singleton cg_proc_status row on a fresh
// database.
func (r *Repo) ProcessingStatus(ctx context.Context) (cgmodel.ProcStatus, error) {
	const op = "cosmic game processing status"
	var out cgmodel.ProcStatus
	var lastEvtID, lastBlock *int64
	err := r.q(ctx).QueryRow(ctx, "SELECT last_evt_id, last_block_num FROM cg_proc_status").Scan(&lastEvtID, &lastBlock)
	if err != nil {
		wrapped := store.WrapError(op, err)
		if !errors.Is(wrapped, store.ErrNotFound) {
			return out, wrapped
		}
		// Fresh database: create the singleton row and report the zero
		// watermark it holds.
		if _, err := r.q(ctx).Exec(ctx, "INSERT INTO cg_proc_status DEFAULT VALUES"); err != nil {
			return out, store.WrapError(op+": insert default row", err)
		}
		if err := r.q(ctx).QueryRow(ctx, "SELECT last_evt_id, last_block_num FROM cg_proc_status").Scan(&lastEvtID, &lastBlock); err != nil {
			return out, store.WrapError(op, err)
		}
	}
	if lastEvtID != nil {
		out.LastEvtIdProcessed = *lastEvtID
	}
	if lastBlock != nil {
		out.LastBlockNum = *lastBlock
	}
	return out, nil
}

// UpdateProcessingStatus persists the ETL watermark.
func (r *Repo) UpdateProcessingStatus(ctx context.Context, status *cgmodel.ProcStatus) error {
	query := "UPDATE cg_proc_status SET last_evt_id = $1, last_block_num = $2"
	_, err := r.q(ctx).Exec(ctx, query, status.LastEvtIdProcessed, status.LastBlockNum)
	return store.WrapError("update cosmic game processing status", err)
}

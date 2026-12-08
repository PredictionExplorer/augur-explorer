package cosmicgame

// Read queries for the V4 art-auction tables (cg_art_auction_*), serving
// the /api/cosmicgame/art_auction/* endpoints. Every list is newest-first
// and offset/limit bounded; by-NFT histories are in event order.

import (
	"context"

	"github.com/jackc/pgx/v5"

	cgmodel "github.com/PredictionExplorer/augur-explorer/internal/model/cosmicgame"
	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

// auctionEventCols are the shared leading columns of every art-auction list
// query; scanAuctionEventRow consumes them in the same order. The tx hash is
// a primary-key subquery so every query gets it without repeating a JOIN.
const auctionEventCols = `t.id,COALESCE(t.evtlog_id,0),t.block_num,t.tx_id,
	COALESCE((SELECT tx_hash FROM transaction WHERE id=t.tx_id),''),
	EXTRACT(EPOCH FROM t.time_stamp)::BIGINT,t.time_stamp`

func scanAuctionEventRow(rows pgx.Rows, rec *cgmodel.AuctionEventRow, rest ...any) error {
	dest := append([]any{
		&rec.RecordId, &rec.EvtLogId, &rec.BlockNum, &rec.TxId, &rec.TxHash,
		&rec.TimeStamp, store.TimeText(&rec.DateTime),
	}, rest...)
	return rows.Scan(dest...)
}

const auctionBatchSelect = `SELECT ` + auctionEventCols + `,
		t.round_num, t.first_nft_id, t.num_nfts,
		EXTRACT(EPOCH FROM t.eligible_at)::BIGINT, t.eligible_at,
		t.opening_bid::TEXT, (t.opening_bid/1e18)::FLOAT8
	FROM cg_art_auction_batch t `

func scanAuctionBatch(rows pgx.Rows, rec *cgmodel.ApiAuctionBatch) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.RoundNum, &rec.FirstNftId, &rec.NumNfts,
		&rec.EligibleAt, store.TimeText(&rec.EligibleDate),
		&rec.OpeningBid, &rec.OpeningBidEth)
}

// ArtAuctionBatches returns registered auction batches newest-first.
func (r *Repo) ArtAuctionBatches(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionBatch, error) {
	query := auctionBatchSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction batches", 16, query, scanAuctionBatch, offset, limit)
}

const auctionBidSelect = `SELECT ` + auctionEventCols + `,
		t.nft_id, t.round_num, ba.addr,
		t.amount::TEXT, (t.amount/1e18)::FLOAT8,
		t.eth_paid::TEXT, (t.eth_paid/1e18)::FLOAT8,
		EXTRACT(EPOCH FROM t.end_at)::BIGINT, t.end_at
	FROM cg_art_auction_bid t JOIN address ba ON t.bidder_aid = ba.address_id `

func scanAuctionBid(rows pgx.Rows, rec *cgmodel.ApiAuctionBid) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.NftId, &rec.RoundNum, &rec.BidderAddr,
		&rec.Amount, &rec.AmountEth, &rec.EthPaid, &rec.EthPaidEth,
		&rec.EndAt, store.TimeText(&rec.EndDate))
}

// ArtAuctionBids returns auction bids newest-first.
func (r *Repo) ArtAuctionBids(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionBid, error) {
	query := auctionBidSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction bids", 32, query, scanAuctionBid, offset, limit)
}

// ArtAuctionBidsByNft returns one NFT's bids in event order.
func (r *Repo) ArtAuctionBidsByNft(ctx context.Context, nftID int64) ([]cgmodel.ApiAuctionBid, error) {
	query := auctionBidSelect + "WHERE t.nft_id = $1 ORDER BY t.id"
	return queryList(ctx, r, "art auction bids by nft", 8, query, scanAuctionBid, nftID)
}

// ArtAuctionBidsByUser returns one bidder's bids newest-first.
func (r *Repo) ArtAuctionBidsByUser(ctx context.Context, userAid int64, offset, limit int) ([]cgmodel.ApiAuctionBid, error) {
	query := auctionBidSelect + "WHERE t.bidder_aid = $1 ORDER BY t.id DESC OFFSET $2 LIMIT $3"
	return queryList(ctx, r, "art auction bids by user", 16, query, scanAuctionBid, userAid, offset, limit)
}

const auctionSettledSelect = `SELECT ` + auctionEventCols + `,
		t.nft_id, t.round_num, wa.addr, t.amount::TEXT, (t.amount/1e18)::FLOAT8
	FROM cg_art_auction_settled t JOIN address wa ON t.winner_aid = wa.address_id `

func scanAuctionSettled(rows pgx.Rows, rec *cgmodel.ApiAuctionSettled) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.NftId, &rec.RoundNum, &rec.WinnerAddr, &rec.Amount, &rec.AmountEth)
}

// ArtAuctionSettlements returns settled auctions newest-first.
func (r *Repo) ArtAuctionSettlements(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionSettled, error) {
	query := auctionSettledSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction settlements", 16, query, scanAuctionSettled, offset, limit)
}

const auctionDeliveredSelect = `SELECT ` + auctionEventCols + `,
		t.nft_id, wa.addr, ra.addr
	FROM cg_art_auction_nft_delivered t
	JOIN address wa ON t.winner_aid = wa.address_id
	JOIN address ra ON t.recipient_aid = ra.address_id `

func scanAuctionDelivered(rows pgx.Rows, rec *cgmodel.ApiAuctionDelivered) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.NftId, &rec.WinnerAddr, &rec.RecipientAddr)
}

// ArtAuctionDeliveries returns claimed (delivered) NFTs newest-first.
func (r *Repo) ArtAuctionDeliveries(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionDelivered, error) {
	query := auctionDeliveredSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction deliveries", 16, query, scanAuctionDelivered, offset, limit)
}

const auctionRefundCreditedSelect = `SELECT ` + auctionEventCols + `,
		t.nft_id, ba.addr, t.amount::TEXT, (t.amount/1e18)::FLOAT8,
		EXISTS(SELECT 1 FROM cg_art_auction_refund_withdrawn w
			WHERE w.bidder_aid = t.bidder_aid
			  AND (w.block_num > t.block_num
			       OR (w.block_num = t.block_num
			           AND COALESCE(w.evtlog_id,0) > COALESCE(t.evtlog_id,0))))
	FROM cg_art_auction_refund_credited t JOIN address ba ON t.bidder_aid = ba.address_id `

func scanAuctionRefundCredited(rows pgx.Rows, rec *cgmodel.ApiAuctionRefundCredited) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.NftId, &rec.BidderAddr, &rec.Amount, &rec.AmountEth, &rec.Withdrawn)
}

// ArtAuctionRefundsCredited returns outbid-refund credits newest-first.
func (r *Repo) ArtAuctionRefundsCredited(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionRefundCredited, error) {
	query := auctionRefundCreditedSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction refunds credited", 16, query, scanAuctionRefundCredited, offset, limit)
}

// ArtAuctionRefundsCreditedByUser returns one bidder's refund credits newest-first.
func (r *Repo) ArtAuctionRefundsCreditedByUser(ctx context.Context, userAid int64, offset, limit int) ([]cgmodel.ApiAuctionRefundCredited, error) {
	query := auctionRefundCreditedSelect + "WHERE t.bidder_aid = $1 ORDER BY t.id DESC OFFSET $2 LIMIT $3"
	return queryList(ctx, r, "art auction refunds credited by user", 8, query, scanAuctionRefundCredited, userAid, offset, limit)
}

const auctionRefundWithdrawnSelect = `SELECT ` + auctionEventCols + `,
		ba.addr, ra.addr, t.amount::TEXT, (t.amount/1e18)::FLOAT8
	FROM cg_art_auction_refund_withdrawn t
	JOIN address ba ON t.bidder_aid = ba.address_id
	JOIN address ra ON t.recipient_aid = ra.address_id `

func scanAuctionRefundWithdrawn(rows pgx.Rows, rec *cgmodel.ApiAuctionRefundWithdrawn) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.BidderAddr, &rec.RecipientAddr, &rec.Amount, &rec.AmountEth)
}

// ArtAuctionRefundsWithdrawn returns refund withdrawals newest-first.
func (r *Repo) ArtAuctionRefundsWithdrawn(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionRefundWithdrawn, error) {
	query := auctionRefundWithdrawnSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction refunds withdrawn", 16, query, scanAuctionRefundWithdrawn, offset, limit)
}

const auctionProceedsSelect = `SELECT ` + auctionEventCols + `,
		t.nft_id, t.round_num, t.amount::TEXT, (t.amount/1e18)::FLOAT8
	FROM cg_art_auction_proceeds t `

func scanAuctionProceeds(rows pgx.Rows, rec *cgmodel.ApiAuctionProceeds) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.NftId, &rec.RoundNum, &rec.Amount, &rec.AmountEth)
}

// ArtAuctionProceeds returns forwarded auction proceeds newest-first.
func (r *Repo) ArtAuctionProceeds(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionProceeds, error) {
	query := auctionProceedsSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction proceeds", 16, query, scanAuctionProceeds, offset, limit)
}

const auctionMintedSelect = `SELECT ` + auctionEventCols + `,
		t.round_num, aa.addr, t.first_nft_id, t.num_nfts
	FROM cg_art_auction_nfts_minted t JOIN address aa ON t.art_auction_aid = aa.address_id `

func scanAuctionMinted(rows pgx.Rows, rec *cgmodel.ApiAuctionMinted) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow,
		&rec.RoundNum, &rec.ArtAuctionAddr, &rec.FirstNftId, &rec.NumNfts)
}

// ArtAuctionMinted returns the game's auction-batch mints newest-first.
func (r *Repo) ArtAuctionMinted(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionMinted, error) {
	query := auctionMintedSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction minted", 16, query, scanAuctionMinted, offset, limit)
}

const auctionConfiguredSelect = `SELECT ` + auctionEventCols + `, aa.addr
	FROM cg_art_auction_configured t JOIN address aa ON t.art_auction_aid = aa.address_id `

func scanAuctionConfigured(rows pgx.Rows, rec *cgmodel.ApiAuctionConfigured) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow, &rec.ArtAuctionAddr)
}

// ArtAuctionConfigured returns ArtAuctionConfigured admin events newest-first.
func (r *Repo) ArtAuctionConfigured(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionConfigured, error) {
	query := auctionConfiguredSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction configured", 4, query, scanAuctionConfigured, offset, limit)
}

const auctionSurplusSelect = `SELECT ` + auctionEventCols + `,
		t.amount::TEXT, (t.amount/1e18)::FLOAT8
	FROM cg_art_auction_surplus t `

func scanAuctionSurplus(rows pgx.Rows, rec *cgmodel.ApiAuctionSurplus) error {
	return scanAuctionEventRow(rows, &rec.AuctionEventRow, &rec.Amount, &rec.AmountEth)
}

// ArtAuctionSurplus returns surplus receipts newest-first.
func (r *Repo) ArtAuctionSurplus(ctx context.Context, offset, limit int) ([]cgmodel.ApiAuctionSurplus, error) {
	query := auctionSurplusSelect + "ORDER BY t.id DESC OFFSET $1 LIMIT $2"
	return queryList(ctx, r, "art auction surplus", 4, query, scanAuctionSurplus, offset, limit)
}

// auctionBidInfoSelect resolves one bid inside its lot's sequence. The seq
// CTE windows over every bid of the same lot (same contract, same NFT) in
// event order — LAG gives the offer this bid raised, LEAD the offer that
// outbid it. The refund subquery finds the credit the outbidding transaction
// booked for this bidder (absent when the leader raised their own offer),
// and the settled join reports the lot's conclusion once one exists.
const auctionBidInfoSelect = `WITH seq AS (
	SELECT t.*,
		ROW_NUMBER() OVER w AS pos,
		COUNT(*) OVER (PARTITION BY t.contract_aid, t.nft_id) AS total,
		LAG(t.bidder_aid) OVER w AS prev_bidder_aid,
		LAG(t.amount) OVER w AS prev_amount,
		LEAD(t.bidder_aid) OVER w AS next_bidder_aid,
		LEAD(t.amount) OVER w AS next_amount,
		LEAD(t.evtlog_id) OVER w AS next_evtlog_id,
		LEAD(t.tx_id) OVER w AS next_tx_id
	FROM cg_art_auction_bid t
	WHERE (t.contract_aid, t.nft_id) =
		(SELECT b.contract_aid, b.nft_id FROM cg_art_auction_bid b WHERE b.evtlog_id = $1)
	WINDOW w AS (PARTITION BY t.contract_aid, t.nft_id
	             ORDER BY t.block_num, COALESCE(t.evtlog_id,0))
)
SELECT t.id,COALESCE(t.evtlog_id,0),t.block_num,t.tx_id,
	COALESCE((SELECT tx_hash FROM transaction WHERE id=t.tx_id),''),
	EXTRACT(EPOCH FROM t.time_stamp)::BIGINT,t.time_stamp,
	t.nft_id, t.round_num, ba.addr,
	t.amount::TEXT, (t.amount/1e18)::FLOAT8,
	t.eth_paid::TEXT, (t.eth_paid/1e18)::FLOAT8,
	EXTRACT(EPOCH FROM t.end_at)::BIGINT, t.end_at,
	t.pos, t.total, (t.next_bidder_aid IS NULL),
	COALESCE(pa.addr,''), COALESCE(t.prev_amount::TEXT,''),
	COALESCE((t.prev_amount/1e18)::FLOAT8,0),
	COALESCE(na.addr,''), COALESCE(t.next_amount::TEXT,''),
	COALESCE((t.next_amount/1e18)::FLOAT8,0), COALESCE(t.next_evtlog_id,0),
	COALESCE(rc.amount::TEXT,''), COALESCE((rc.amount/1e18)::FLOAT8,0),
	(st.id IS NOT NULL), COALESCE(wa.addr,''),
	COALESCE(st.amount::TEXT,''), COALESCE((st.amount/1e18)::FLOAT8,0),
	(st.id IS NOT NULL AND t.next_bidder_aid IS NULL
	 AND st.winner_aid = t.bidder_aid AND st.amount = t.amount)
FROM seq t
JOIN address ba ON t.bidder_aid = ba.address_id
LEFT JOIN address pa ON t.prev_bidder_aid = pa.address_id
LEFT JOIN address na ON t.next_bidder_aid = na.address_id
LEFT JOIN cg_art_auction_refund_credited rc
	ON rc.tx_id = t.next_tx_id AND rc.nft_id = t.nft_id
	AND rc.bidder_aid = t.bidder_aid
LEFT JOIN cg_art_auction_settled st
	ON st.contract_aid = t.contract_aid AND st.nft_id = t.nft_id
LEFT JOIN address wa ON st.winner_aid = wa.address_id
WHERE t.evtlog_id = $1`

// ArtAuctionBidInfo returns one bid with its lot context, or store.ErrNotFound.
func (r *Repo) ArtAuctionBidInfo(ctx context.Context, evtlogID int64) (cgmodel.ApiAuctionBidInfo, error) {
	const op = "art auction bid info"
	var rec cgmodel.ApiAuctionBidInfo
	err := r.q(ctx).QueryRow(ctx, auctionBidInfoSelect, evtlogID).Scan(
		&rec.RecordId, &rec.EvtLogId, &rec.BlockNum, &rec.TxId, &rec.TxHash,
		&rec.TimeStamp, store.TimeText(&rec.DateTime),
		&rec.NftId, &rec.RoundNum, &rec.BidderAddr,
		&rec.Amount, &rec.AmountEth, &rec.EthPaid, &rec.EthPaidEth,
		&rec.EndAt, store.TimeText(&rec.EndDate),
		&rec.BidPosition, &rec.TotalBids, &rec.IsLeading,
		&rec.PrevBidderAddr, &rec.PrevAmount, &rec.PrevAmountEth,
		&rec.OutbidByAddr, &rec.OutbidAmount, &rec.OutbidAmountEth,
		&rec.OutbidEvtLogId, &rec.RefundAmount, &rec.RefundAmountEth,
		&rec.Settled, &rec.WinnerAddr, &rec.WinAmount, &rec.WinAmountEth,
		&rec.IsWinningBid,
	)
	if err != nil {
		return cgmodel.ApiAuctionBidInfo{}, store.WrapError(op, err)
	}
	return rec, nil
}

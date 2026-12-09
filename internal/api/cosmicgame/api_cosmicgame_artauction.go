package cosmicgame

// Endpoints over the V4 art-auction tables (cg_art_auction_*). Every list
// answers the standard envelope {status, error, <Key>, Offset, Limit}; the
// by-NFT history is unpaged (one auction sees a handful of bids).

import (
	"context"
	"errors"
	"net/http"

	"github.com/PredictionExplorer/augur-explorer/internal/api/common"
	"github.com/PredictionExplorer/augur-explorer/internal/api/httpx"
	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

// artAuctionList answers one offset/limit list endpoint: fetch runs the
// store read and the result is placed under key in the envelope.
func (a *API) artAuctionList(c *httpx.Context, key string, fetch func(ctx context.Context, offset, limit int) (any, error)) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	if !a.dbInitialized() {
		common.RespondErrorJSON(c, "Database link wasn't configured")
		return
	}
	success, offset, limit := common.ParseOffsetLimitParamsJSON(c)
	if !success {
		return
	}
	rows, err := fetch(c.Request.Context(), offset, limit)
	if err != nil {
		a.respondStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.H{
		"status": 1,
		"error":  "",
		key:      rows,
		"Offset": offset,
		"Limit":  limit,
	})
}

// artAuctionListByUser is artAuctionList with a {user_addr} resolved to its
// address id first; an unindexed address answers an empty list, matching
// what the indexer knows.
func (a *API) artAuctionListByUser(c *httpx.Context, key string, fetch func(ctx context.Context, userAid int64, offset, limit int) (any, error)) {
	a.artAuctionList(c, key, func(ctx context.Context, offset, limit int) (any, error) {
		userAid, err := a.store.LookupAddressID(ctx, c.Param("user_addr"))
		if err != nil {
			return []struct{}{}, nil
		}
		return fetch(ctx, userAid, offset, limit)
	})
}

func (a *API) handleArtAuctionBatches(c *httpx.Context) {
	a.artAuctionList(c, "Batches", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionBatches(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionBids(c *httpx.Context) {
	a.artAuctionList(c, "Bids", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionBids(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionBidsByNft(c *httpx.Context) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	if !a.dbInitialized() {
		common.RespondErrorJSON(c, "Database link wasn't configured")
		return
	}
	pNftID := c.Param("nft_id")
	nftID, success := common.ParseIntFromRemoteOrError(c, JSON, &pNftID)
	if !success {
		return
	}
	bids, err := a.repo.ArtAuctionBidsByNft(c.Request.Context(), nftID)
	if err != nil {
		a.respondStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.H{
		"status": 1,
		"error":  "",
		"NftId":  nftID,
		"Bids":   bids,
	})
}

func (a *API) handleArtAuctionBidsByUser(c *httpx.Context) {
	a.artAuctionListByUser(c, "Bids", func(ctx context.Context, userAid int64, offset, limit int) (any, error) {
		return a.repo.ArtAuctionBidsByUser(ctx, userAid, offset, limit)
	})
}

// handleArtAuctionBidInfo answers one bid with its lot context (position,
// raised/outbid offers, refund credit, conclusion) — the auction counterpart
// of /api/cosmicgame/bid/info/{evtlog_id}.
func (a *API) handleArtAuctionBidInfo(c *httpx.Context) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	if !a.dbInitialized() {
		common.RespondErrorJSON(c, "Database link wasn't configured")
		return
	}
	pEvtlogID := c.Param("evtlog_id")
	evtlogID, success := common.ParseIntFromRemoteOrError(c, JSON, &pEvtlogID)
	if !success {
		return
	}
	info, err := a.repo.ArtAuctionBidInfo(c.Request.Context(), evtlogID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			common.RespondErrorJSON(c, "record not found")
			return
		}
		a.respondStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.H{
		"status":  1,
		"error":   "",
		"BidInfo": info,
	})
}

// handleArtAuctionLotInfo answers one lot's lifecycle summary (batch terms,
// bidding state, refunds, settlement, delivery, proceeds) — the auction
// counterpart of /api/cosmicgame/round/info/{prize_num}. A lot exists once
// a registered batch covers its NFT id.
func (a *API) handleArtAuctionLotInfo(c *httpx.Context) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	if !a.dbInitialized() {
		common.RespondErrorJSON(c, "Database link wasn't configured")
		return
	}
	pNftID := c.Param("nft_id")
	nftID, success := common.ParseIntFromRemoteOrError(c, JSON, &pNftID)
	if !success {
		return
	}
	info, err := a.repo.ArtAuctionLotInfo(c.Request.Context(), nftID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			common.RespondErrorJSON(c, "record not found")
			return
		}
		a.respondStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.H{
		"status":  1,
		"error":   "",
		"LotInfo": info,
	})
}

// handleArtAuctionUserInfo answers one address's auction activity summary —
// the auction counterpart of /api/cosmicgame/user/info/{user_addr}. An
// address the indexer never saw answers all zeros, matching the by-user
// lists' empty-list convention.
func (a *API) handleArtAuctionUserInfo(c *httpx.Context) {
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	if !a.dbInitialized() {
		common.RespondErrorJSON(c, "Database link wasn't configured")
		return
	}
	userAddr := c.Param("user_addr")
	// An unindexed wallet answers all zeros: aid 0 matches no rows, and the
	// summary query always returns exactly one (zero-valued) row.
	userAid, err := a.store.LookupAddressID(c.Request.Context(), userAddr)
	if err != nil {
		userAid = 0
	}
	info, err := a.repo.ArtAuctionUserInfo(c.Request.Context(), userAid)
	if err != nil {
		a.respondStoreError(c, err)
		return
	}
	info.UserAddr = userAddr
	c.JSON(http.StatusOK, httpx.H{
		"status":   1,
		"error":    "",
		"UserInfo": info,
	})
}

func (a *API) handleArtAuctionSettlements(c *httpx.Context) {
	a.artAuctionList(c, "Settlements", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionSettlements(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionDeliveries(c *httpx.Context) {
	a.artAuctionList(c, "Deliveries", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionDeliveries(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionRefundsCredited(c *httpx.Context) {
	a.artAuctionList(c, "Refunds", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionRefundsCredited(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionRefundsCreditedByUser(c *httpx.Context) {
	a.artAuctionListByUser(c, "Refunds", func(ctx context.Context, userAid int64, offset, limit int) (any, error) {
		return a.repo.ArtAuctionRefundsCreditedByUser(ctx, userAid, offset, limit)
	})
}

func (a *API) handleArtAuctionRefundsWithdrawn(c *httpx.Context) {
	a.artAuctionList(c, "Withdrawals", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionRefundsWithdrawn(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionProceeds(c *httpx.Context) {
	a.artAuctionList(c, "Proceeds", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionProceeds(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionMinted(c *httpx.Context) {
	a.artAuctionList(c, "Minted", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionMinted(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionConfigured(c *httpx.Context) {
	a.artAuctionList(c, "Configured", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionConfigured(ctx, offset, limit)
	})
}

func (a *API) handleArtAuctionSurplus(c *httpx.Context) {
	a.artAuctionList(c, "Surplus", func(ctx context.Context, offset, limit int) (any, error) {
		return a.repo.ArtAuctionSurplus(ctx, offset, limit)
	})
}

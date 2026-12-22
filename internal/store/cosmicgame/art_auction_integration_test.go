//go:build integration

package cosmicgame

// Read suite for the V4 art-auction queries (art_auction.go), pinned against
// the 05_artauction.sql fixture: one announced auction contract (aid 34),
// round 0's batch of lots 100..107, bidding on lots 101 (outbid + refund +
// self-raise) and 102 (anti-snipe extension), both settled/delivered with
// proceeds forwarded, one surplus sweep. Lots 100 and 103..107 are unsold.

import (
	"context"
	"errors"
	"testing"

	"github.com/PredictionExplorer/augur-explorer/internal/store"
)

func TestArtAuctionLists(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	golden(t, "art_auction_configured", func() any {
		recs, err := r.ArtAuctionConfigured(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionConfigured: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_minted", func() any {
		recs, err := r.ArtAuctionMinted(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionMinted: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_batches", func() any {
		recs, err := r.ArtAuctionBatches(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionBatches: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_settlements", func() any {
		recs, err := r.ArtAuctionSettlements(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionSettlements: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_deliveries", func() any {
		recs, err := r.ArtAuctionDeliveries(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionDeliveries: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_proceeds", func() any {
		recs, err := r.ArtAuctionProceeds(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionProceeds: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_surplus", func() any {
		recs, err := r.ArtAuctionSurplus(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionSurplus: %v", err)
		}
		return recs
	})
}

func TestArtAuctionBids(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	golden(t, "art_auction_bids", func() any {
		recs, err := r.ArtAuctionBids(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionBids: %v", err)
		}
		return recs
	})
	// Newest-first paging: skip bob's snipe, take two.
	golden(t, "art_auction_bids_paged", func() any {
		recs, err := r.ArtAuctionBids(ctx, 1, 2)
		if err != nil {
			t.Fatalf("ArtAuctionBids(paged): %v", err)
		}
		return recs
	})
	// Lot 101's history in event order: carol, dave's dethrone, dave's raise.
	golden(t, "art_auction_bids_nft_101", func() any {
		recs, err := r.ArtAuctionBidsByNft(ctx, 101)
		if err != nil {
			t.Fatalf("ArtAuctionBidsByNft(101): %v", err)
		}
		return recs
	})
	// Dave bid twice, both on lot 101.
	golden(t, "art_auction_bids_user_dave", func() any {
		recs, err := r.ArtAuctionBidsByUser(ctx, aidDave, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionBidsByUser(dave): %v", err)
		}
		return recs
	})
	if recs, err := r.ArtAuctionBidsByNft(ctx, 100); err != nil || len(recs) != 0 {
		t.Errorf("bids on unsold lot 100: got %d recs, err %v; want empty", len(recs), err)
	}
}

func TestArtAuctionRefunds(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	// Carol's credit is withdrawn, alice's is outstanding.
	golden(t, "art_auction_refunds_credited", func() any {
		recs, err := r.ArtAuctionRefundsCredited(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionRefundsCredited: %v", err)
		}
		return recs
	})
	golden(t, "art_auction_refunds_credited_alice", func() any {
		recs, err := r.ArtAuctionRefundsCreditedByUser(ctx, aidAlice, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionRefundsCreditedByUser(alice): %v", err)
		}
		return recs
	})
	golden(t, "art_auction_refunds_withdrawn", func() any {
		recs, err := r.ArtAuctionRefundsWithdrawn(ctx, 0, 100)
		if err != nil {
			t.Fatalf("ArtAuctionRefundsWithdrawn: %v", err)
		}
		return recs
	})
}

func TestArtAuctionBidInfo(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	// Dave's dethroning bid (evtlog 5807): booked carol's refund in the same
	// transaction, and was itself later overtaken by dave's raise.
	golden(t, "art_auction_bid_info_5807", func() any {
		rec, err := r.ArtAuctionBidInfo(ctx, 5807)
		if err != nil {
			t.Fatalf("ArtAuctionBidInfo(5807): %v", err)
		}
		return rec
	})
	// Bob's anti-snipe bid (evtlog 5812): extended the close and won.
	golden(t, "art_auction_bid_info_5812", func() any {
		rec, err := r.ArtAuctionBidInfo(ctx, 5812)
		if err != nil {
			t.Fatalf("ArtAuctionBidInfo(5812): %v", err)
		}
		return rec
	})
	if _, err := r.ArtAuctionBidInfo(ctx, 999_999); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("ArtAuctionBidInfo(999999) = %v, want ErrNotFound", err)
	}
}

func TestArtAuctionLotInfo(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	// Lot 101: full lifecycle (3 bids, settled to dave, delivered to emma,
	// proceeds forwarded).
	golden(t, "art_auction_lot_info_101", func() any {
		rec, err := r.ArtAuctionLotInfo(ctx, 101)
		if err != nil {
			t.Fatalf("ArtAuctionLotInfo(101): %v", err)
		}
		return rec
	})
	// Lot 100: registered but never bid on.
	golden(t, "art_auction_lot_info_100", func() any {
		rec, err := r.ArtAuctionLotInfo(ctx, 100)
		if err != nil {
			t.Fatalf("ArtAuctionLotInfo(100): %v", err)
		}
		return rec
	})
	// NFT id outside any registered batch.
	if _, err := r.ArtAuctionLotInfo(ctx, 999_999); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("ArtAuctionLotInfo(999999) = %v, want ErrNotFound", err)
	}
}

func TestArtAuctionUserInfo(t *testing.T) {
	r := repo(t)
	ctx := context.Background()

	// Carol: one bid, outbid, refund credited and withdrawn (zero balance).
	golden(t, "art_auction_user_info_carol", func() any {
		rec, err := r.ArtAuctionUserInfo(ctx, aidCarol)
		if err != nil {
			t.Fatalf("ArtAuctionUserInfo(carol): %v", err)
		}
		return rec
	})
	// Alice: outbid on lot 102, credit still outstanding.
	golden(t, "art_auction_user_info_alice", func() any {
		rec, err := r.ArtAuctionUserInfo(ctx, aidAlice)
		if err != nil {
			t.Fatalf("ArtAuctionUserInfo(alice): %v", err)
		}
		return rec
	})
	// Dave: won and took delivery of lot 101, never refunded.
	golden(t, "art_auction_user_info_dave", func() any {
		rec, err := r.ArtAuctionUserInfo(ctx, aidDave)
		if err != nil {
			t.Fatalf("ArtAuctionUserInfo(dave): %v", err)
		}
		return rec
	})
	// Emma only received a delivery; she never bid, so she reads as zeros.
	rec, err := r.ArtAuctionUserInfo(ctx, aidEmma)
	if err != nil {
		t.Fatalf("ArtAuctionUserInfo(emma): %v", err)
	}
	if rec.NumBids != 0 || rec.NumLotsWon != 0 || rec.RefundBalance != "0" {
		t.Errorf("ArtAuctionUserInfo(emma) = %+v, want all zeros", rec)
	}
}

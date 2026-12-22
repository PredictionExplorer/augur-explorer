//go:build integration

// V4 art-auction pipeline tests: every CosmicSignatureArtAuction event (plus
// the game proxy's V4 announcements) driven through the production pipeline,
// the dynamic watched-address set (art_auctions.go), and the announcement-
// window backfill/recovery paths. Scripted like story_test.go: one realistic
// lifecycle, cumulative state pinned as a golden snapshot diff.
package cosmicgame

import (
	"context"
	"math/big"
	"path/filepath"
	"sync"
	"testing"

	ethcommon "github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/PredictionExplorer/augur-explorer/internal/testutil"
)

// Auction-contract fixture addresses (digit-only, harness convention).
const (
	fxArtAuction1 = "0x3400000000000000000000000000000000000034"
	fxArtAuction2 = "0x3500000000000000000000000000000000000035"
)

// milliEth converts thousandths of an ether to wei.
func milliEth(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), big.NewInt(1_000_000_000_000_000))
}

// artAuctionLifecycle is the scripted V4 story: announcement, opening-bid
// setting, ChaosZero funding, round 0's batch of eight lots, a bidding war
// on lot 101 (dethrone + same-tx refund credit, withdrawal, self-raise),
// settlement, delivery, proceeds and a surplus sweep. Block numbers are
// absolute (the fake chain is shared across tests; each test uses a
// disjoint range).
func artAuctionLifecycle(startBlock int64) []storyTx {
	b := func(offset int64) int64 { return startBlock + offset }
	auction := fxArtAuction1

	return []storyTx{
		// Game upgrade initializer: announce the auction contract and the
		// opening bid; fund ChaosZero cycle 0.
		{block: b(0), to: fxGameAddr, logs: []fixtureLog{
			{TopicArtAuctionConfigured, func(t *testing.T) *types.Log {
				return buildLog(t, gameV4ABI, "ArtAuctionConfigured", addr(fxGameAddr),
					[]any{addr(auction)}, nil)
			}},
			{TopicArtAuctionOpeningBidChanged, func(t *testing.T) *types.Log {
				return buildLog(t, gameV4ABI, "ArtAuctionOpeningBidChanged", addr(fxGameAddr),
					nil, []any{milliEth(1)})
			}},
			{TopicChaosZeroCycleFunded, func(t *testing.T) *types.Log {
				return buildLog(t, gameV4ABI, "ChaosZeroCycleFunded", addr(fxGameAddr),
					[]any{addr(fxCharityRcv), bigInt(0)}, []any{eth(8000), eth(8000)})
			}},
		}},
		// Round 0's claim mints lots 100..107 into the auction's custody;
		// the auction registers the batch in the same transaction
		// (eligible 7 days later, 1767908400).
		{block: b(1), to: fxGameAddr, logs: []fixtureLog{
			{TopicArtAuctionNftsMinted, func(t *testing.T) *types.Log {
				return buildLog(t, gameV4ABI, "ArtAuctionNftsMinted", addr(fxGameAddr),
					[]any{bigInt(0), addr(auction), bigInt(100)}, []any{bigInt(8)})
			}},
			{TopicAuctionBatchRegistered, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionBatchRegistered", addr(auction),
					[]any{bigInt(0), bigInt(100)},
					[]any{bigInt(8), bigInt(1767908400), milliEth(1)})
			}},
		}},
		// Carol opens lot 101 at the minimum; 48-hour close.
		{block: b(2), to: auction, logs: []fixtureLog{
			{TopicAuctionBidPlaced, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionBidPlaced", addr(auction),
					[]any{bigInt(101), bigInt(0), addr(fxCarol)},
					[]any{milliEth(1), milliEth(1), bigInt(1768081800)})
			}},
		}},
		// Dave dethrones carol: her whole stake is credited back in the
		// same transaction.
		{block: b(3), to: auction, logs: []fixtureLog{
			{TopicAuctionBidPlaced, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionBidPlaced", addr(auction),
					[]any{bigInt(101), bigInt(0), addr(fxDave)},
					[]any{milliEth(2), milliEth(2), bigInt(1768081800)})
			}},
			{TopicAuctionRefundCredited, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionRefundCredited", addr(auction),
					[]any{addr(fxCarol), bigInt(101)}, []any{milliEth(1)})
			}},
		}},
		// Carol withdraws her refund balance.
		{block: b(4), to: auction, logs: []fixtureLog{
			{TopicAuctionRefundWithdrawn, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionRefundWithdrawn", addr(auction),
					[]any{addr(fxCarol), addr(fxCarol)}, []any{milliEth(1)})
			}},
		}},
		// Dave raises his own standing offer, paying only the difference.
		{block: b(5), to: auction, logs: []fixtureLog{
			{TopicAuctionBidPlaced, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionBidPlaced", addr(auction),
					[]any{bigInt(101), bigInt(0), addr(fxDave)},
					[]any{milliEth(3), milliEth(1), bigInt(1768081800)})
			}},
		}},
		// After the close: settle to dave, deliver to emma, forward the
		// proceeds, sweep a forced-ETH surplus.
		{block: b(6), to: auction, logs: []fixtureLog{
			{TopicAuctionSettled, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionSettled", addr(auction),
					[]any{bigInt(101), bigInt(0), addr(fxDave)}, []any{milliEth(3)})
			}},
		}},
		{block: b(7), to: auction, logs: []fixtureLog{
			{TopicAuctionNftDelivered, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionNftDelivered", addr(auction),
					[]any{bigInt(101), addr(fxDave), addr(fxEmma)}, nil)
			}},
			{TopicAuctionProceedsForwarded, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionProceedsForwarded", addr(auction),
					[]any{bigInt(101), bigInt(0)}, []any{milliEth(3)})
			}},
			{TopicAuctionSurplusForwarded, func(t *testing.T) *types.Log {
				return buildLog(t, artAuctionABI, "AuctionSurplusForwarded", addr(auction),
					nil, []any{big.NewInt(500_000_000_000_000)})
			}},
		}},
	}
}

// TestArtAuctionLifecycleGolden drives the scripted V4 story through the
// production pipeline and pins the cumulative database state: all twelve
// art-auction store handlers, the decode path of every event, and the
// dynamic-source routing of the auction contract's own events (which only
// works if storeArtAuctionConfigured grew the watched set first).
func TestArtAuctionLifecycleGolden(t *testing.T) {
	resetDB(t)
	base := snapshot(t)

	// The game's announcement must grow the live set and fire the
	// new-contract hook exactly once.
	var mu sync.Mutex
	var announced []ethcommon.Address
	testHandlers.SetOnNewArtAuction(func(_ context.Context, auction ethcommon.Address, _ int64) {
		mu.Lock()
		defer mu.Unlock()
		announced = append(announced, auction)
	})

	ingestStory(t, artAuctionLifecycle(7000))

	mu.Lock()
	if len(announced) != 1 || announced[0] != addr(fxArtAuction1) {
		t.Errorf("new-auction hook calls = %v, want exactly [%s]", announced, fxArtAuction1)
	}
	mu.Unlock()
	if got := testHandlers.ArtAuctions(); len(got) != 1 || got[0] != addr(fxArtAuction1) {
		t.Errorf("ArtAuctions() = %v, want [%s]", got, fxArtAuction1)
	}

	after := snapshot(t)
	diff, err := testutil.DiffSnapshots(base, after)
	if err != nil {
		t.Fatalf("diffing snapshots: %v", err)
	}
	testutil.CompareGolden(t, filepath.Join("testdata", "golden", "artauction_lifecycle.json"), diff)

	// Reprocessing every event (the delete-then-insert recovery path) must
	// leave the state unchanged.
	err = dbStore.InTx(context.Background(), func(ctx context.Context) error {
		rows, err := testDB.SQL.QueryContext(ctx, `SELECT id FROM evt_log ORDER BY id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, id := range ids {
			if err := testProcess(ctx, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("reprocessing events: %v", err)
	}
	requireNoDiff(t, after, snapshot(t), "state after reprocessing every event")
}

// TestArtAuctionWatchSetGrowth pins the dynamic-set semantics: a repeated
// announcement of a known contract stores its row but does not re-fire the
// hook; a second contract joins the set alongside the first (watch-forever:
// nothing is ever removed).
func TestArtAuctionWatchSetGrowth(t *testing.T) {
	resetDB(t)

	var mu sync.Mutex
	var announced []ethcommon.Address
	testHandlers.SetOnNewArtAuction(func(_ context.Context, auction ethcommon.Address, _ int64) {
		mu.Lock()
		defer mu.Unlock()
		announced = append(announced, auction)
	})

	configured := func(block int64, auction string) {
		lg := buildLog(t, gameV4ABI, "ArtAuctionConfigured", addr(fxGameAddr),
			[]any{addr(auction)}, nil)
		ingestTx(t, block, addr(fxGameAddr), 0, []*types.Log{lg})
	}

	configured(7100, fxArtAuction1)
	configured(7101, fxArtAuction1) // re-announcement of a known contract
	configured(7102, fxArtAuction2) // replacement contract joins the set

	mu.Lock()
	want := []ethcommon.Address{addr(fxArtAuction1), addr(fxArtAuction2)}
	if len(announced) != 2 || announced[0] != want[0] || announced[1] != want[1] {
		t.Errorf("hook calls = %v, want %v (no re-fire for a known contract)", announced, want)
	}
	mu.Unlock()

	if got := testHandlers.ArtAuctions(); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("ArtAuctions() = %v, want %v", got, want)
	}

	var rows int
	if err := testDB.SQL.QueryRow(`SELECT COUNT(*) FROM cg_art_auction_configured`).Scan(&rows); err != nil {
		t.Fatalf("counting announcements: %v", err)
	}
	if rows != 3 {
		t.Errorf("cg_art_auction_configured rows = %d, want 3 (every announcement kept)", rows)
	}
}

// TestArtAuctionRecoverEvents rehearses the announcement-window hazard: the
// auction contract's first events are already on chain when its announcement
// is processed (they were fetched before the address joined the filter set,
// so they never reached PostgreSQL). RecoverArtAuctionEvents must backfill
// and process them from the announcement history, and running it twice must
// change nothing.
func TestArtAuctionRecoverEvents(t *testing.T) {
	resetDB(t)
	ctx := context.Background()

	// The announcement lands through the normal pipeline...
	lg := buildLog(t, gameV4ABI, "ArtAuctionConfigured", addr(fxGameAddr),
		[]any{addr(fxArtAuction1)}, nil)
	ingestTx(t, 7200, addr(fxGameAddr), 0, []*types.Log{lg})

	// ...but the contract's first events exist only on the chain (staged,
	// never ingested): the dropped-window scenario.
	batchLog := buildLog(t, artAuctionABI, "AuctionBatchRegistered", addr(fxArtAuction1),
		[]any{bigInt(0), bigInt(100)},
		[]any{bigInt(8), bigInt(1767908400), milliEth(1)})
	stageTx(t, 7201, addr(fxArtAuction1), 0, []*types.Log{batchLog})
	bidLog := buildLog(t, artAuctionABI, "AuctionBidPlaced", addr(fxArtAuction1),
		[]any{bigInt(101), bigInt(0), addr(fxCarol)},
		[]any{milliEth(1), milliEth(1), bigInt(1768081800)})
	stageTx(t, 7202, addr(fxArtAuction1), 0, []*types.Log{bidLog})

	if err := testHandlers.RecoverArtAuctionEvents(ctx, testIndexer, testProcess, 7202); err != nil {
		t.Fatalf("RecoverArtAuctionEvents: %v", err)
	}

	var batches, bids int
	if err := testDB.SQL.QueryRow(`SELECT COUNT(*) FROM cg_art_auction_batch`).Scan(&batches); err != nil {
		t.Fatalf("counting batches: %v", err)
	}
	if err := testDB.SQL.QueryRow(`SELECT COUNT(*) FROM cg_art_auction_bid`).Scan(&bids); err != nil {
		t.Fatalf("counting bids: %v", err)
	}
	if batches != 1 || bids != 1 {
		t.Fatalf("after recovery: %d batches, %d bids; want 1 and 1", batches, bids)
	}

	// Idempotency: the startup pass runs unconditionally, so a second run
	// (and a targeted re-backfill) must be no-ops.
	recovered := snapshot(t)
	if err := testHandlers.RecoverArtAuctionEvents(ctx, testIndexer, testProcess, 7202); err != nil {
		t.Fatalf("second RecoverArtAuctionEvents: %v", err)
	}
	stats, err := testHandlers.BackfillArtAuctionEvents(ctx, testIndexer, testProcess,
		addr(fxArtAuction1), 7201, 7202)
	if err != nil {
		t.Fatalf("BackfillArtAuctionEvents: %v", err)
	}
	if stats.Inserted != 0 || stats.Skipped == 0 {
		t.Errorf("re-backfill inserted %d, skipped %d; want 0 inserted, >0 skipped", stats.Inserted, stats.Skipped)
	}
	requireNoDiff(t, recovered, snapshot(t), "state after repeated recovery")

	// An inverted range is a guarded no-op.
	if _, err := testHandlers.BackfillArtAuctionEvents(ctx, testIndexer, testProcess,
		addr(fxArtAuction1), 7202, 7201); err != nil {
		t.Errorf("inverted-range backfill: %v, want nil", err)
	}
}

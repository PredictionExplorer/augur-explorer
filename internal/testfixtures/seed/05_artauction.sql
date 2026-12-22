-- V4 art-auction fixture: one announced CosmicSignatureArtAuction contract
-- and a complete batch lifecycle over round 0's eight custody lots.
--
-- The story (all amounts wei; lots are NFT ids 100..107):
--   * The game announces the auction contract and the 0.001 ETH opening bid,
--     and funds ChaosZero cycle 0 (block 400).
--   * Round 0's batch registers: lots 100..107, eligible exactly 7 days
--     later (block 401).
--   * Lot 101: carol opens at the minimum (0.001 ETH, 48-hour window), dave
--     dethrones her with 0.002 (carol's full stake booked as a refund credit
--     in the same transaction; she withdraws it two blocks later), then dave
--     raises himself to 0.003 paying only the 0.001 difference. Settled to
--     dave after the close; he directs delivery to emma; proceeds forwarded.
--   * Lot 102: alice opens at 0.001; bob outbids with 300 s left, so the
--     anti-snipe rule pushes the close to now + 10 minutes. Settled to bob,
--     delivered to himself, proceeds forwarded. Alice's refund credit stays
--     unwithdrawn (an outstanding balance).
--   * Lots 100 and 103..107 attract no offers (unsold).
--   * A forced-ETH surplus of 0.0005 is swept into the game (block 414).
--
-- Every row satisfies scripts/validate-db.sql Section K: 8 lots per batch,
-- eligibility = registration + 7 days, first offer >= opening bid, raises
-- >= ceil(prev/10), eth_paid = escrow delta, refund credits same-tx and
-- exact, withdrawals empty the whole balance, settlements record the leading
-- offer after the close, deliveries/proceeds winner- and amount-exact.
-- (The shared fixture's evt_log rows carry fake topic signatures, so the
-- validator's topic-reconciliation section does not run against this
-- database; the harness in internal/store/cosmicgame keeps its own.)

-- ---------------------------------------------------------------------------
-- Addresses
-- ---------------------------------------------------------------------------
INSERT INTO address(address_id, block_num, tx_id, addr) VALUES
  (34, 400, 1401, '0x3400000000000000000000000000000000000034'); -- CosmicSignatureArtAuction

-- ---------------------------------------------------------------------------
-- Blocks 400..414 (explicit timestamps: the auction spans 7 days of
-- eligibility delay plus a 48-hour bidding window, far wider than the
-- layer-1 fixture's 100-second spacing)
-- ---------------------------------------------------------------------------
INSERT INTO block(block_num, ts, block_hash, parent_hash) VALUES
  (400, TO_TIMESTAMP(1767300000), '0xb000000000000000000000000000000000000000000000000000000000000400', '0xb000000000000000000000000000000000000000000000000000000000000399'),
  (401, TO_TIMESTAMP(1767303600), '0xb000000000000000000000000000000000000000000000000000000000000401', '0xb000000000000000000000000000000000000000000000000000000000000400'),
  (402, TO_TIMESTAMP(1767909000), '0xb000000000000000000000000000000000000000000000000000000000000402', '0xb000000000000000000000000000000000000000000000000000000000000401'),
  (403, TO_TIMESTAMP(1767912600), '0xb000000000000000000000000000000000000000000000000000000000000403', '0xb000000000000000000000000000000000000000000000000000000000000402'),
  (404, TO_TIMESTAMP(1767916200), '0xb000000000000000000000000000000000000000000000000000000000000404', '0xb000000000000000000000000000000000000000000000000000000000000403'),
  (405, TO_TIMESTAMP(1767919800), '0xb000000000000000000000000000000000000000000000000000000000000405', '0xb000000000000000000000000000000000000000000000000000000000000404'),
  (406, TO_TIMESTAMP(1767923400), '0xb000000000000000000000000000000000000000000000000000000000000406', '0xb000000000000000000000000000000000000000000000000000000000000405'),
  (407, TO_TIMESTAMP(1768095900), '0xb000000000000000000000000000000000000000000000000000000000000407', '0xb000000000000000000000000000000000000000000000000000000000000406'),
  (408, TO_TIMESTAMP(1768099200), '0xb000000000000000000000000000000000000000000000000000000000000408', '0xb000000000000000000000000000000000000000000000000000000000000407'),
  (409, TO_TIMESTAMP(1768102800), '0xb000000000000000000000000000000000000000000000000000000000000409', '0xb000000000000000000000000000000000000000000000000000000000000408'),
  (410, TO_TIMESTAMP(1768106400), '0xb000000000000000000000000000000000000000000000000000000000000410', '0xb000000000000000000000000000000000000000000000000000000000000409'),
  (411, TO_TIMESTAMP(1768110000), '0xb000000000000000000000000000000000000000000000000000000000000411', '0xb000000000000000000000000000000000000000000000000000000000000410'),
  (412, TO_TIMESTAMP(1768113600), '0xb000000000000000000000000000000000000000000000000000000000000412', '0xb000000000000000000000000000000000000000000000000000000000000411'),
  (413, TO_TIMESTAMP(1768117200), '0xb000000000000000000000000000000000000000000000000000000000000413', '0xb000000000000000000000000000000000000000000000000000000000000412'),
  (414, TO_TIMESTAMP(1768120800), '0xb000000000000000000000000000000000000000000000000000000000000414', '0xb000000000000000000000000000000000000000000000000000000000000413');

-- ---------------------------------------------------------------------------
-- Transactions 1401..1415
-- ---------------------------------------------------------------------------
INSERT INTO transaction(id, block_num, from_aid, to_aid, tx_hash) VALUES
  (1401, 400, 21, 2,  '0xf000000000000000000000000000000000000000000000000000000000001401'), -- admin: configure auction + opening bid + fund ChaosZero
  (1402, 401, 21, 2,  '0xf000000000000000000000000000000000000000000000000000000000001402'), -- round 0 batch mint + registration
  (1403, 402, 23, 34, '0xf000000000000000000000000000000000000000000000000000000000001403'), -- carol opens lot 101
  (1404, 403, 24, 34, '0xf000000000000000000000000000000000000000000000000000000000001404'), -- dave outbids carol (refund credited)
  (1405, 404, 23, 34, '0xf000000000000000000000000000000000000000000000000000000000001405'), -- carol withdraws her refund
  (1406, 405, 24, 34, '0xf000000000000000000000000000000000000000000000000000000000001406'), -- dave raises his own offer
  (1407, 406, 21, 34, '0xf000000000000000000000000000000000000000000000000000000000001407'), -- alice opens lot 102
  (1408, 407, 22, 34, '0xf000000000000000000000000000000000000000000000000000000000001408'), -- bob snipes lot 102 (anti-snipe extension)
  (1409, 408, 24, 34, '0xf000000000000000000000000000000000000000000000000000000000001409'), -- settle lot 101
  (1410, 409, 24, 34, '0xf000000000000000000000000000000000000000000000000000000000001410'), -- dave delivers lot 101 to emma
  (1411, 410, 21, 34, '0xf000000000000000000000000000000000000000000000000000000000001411'), -- forward lot 101 proceeds
  (1412, 411, 22, 34, '0xf000000000000000000000000000000000000000000000000000000000001412'), -- settle lot 102
  (1413, 412, 22, 34, '0xf000000000000000000000000000000000000000000000000000000000001413'), -- bob delivers lot 102 to himself
  (1414, 413, 21, 34, '0xf000000000000000000000000000000000000000000000000000000000001414'), -- forward lot 102 proceeds
  (1415, 414, 21, 34, '0xf000000000000000000000000000000000000000000000000000000000001415'); -- sweep surplus

-- ---------------------------------------------------------------------------
-- Event logs 5801..5820 (fake topic signatures, fixture convention)
-- ---------------------------------------------------------------------------
INSERT INTO evt_log(id, block_num, tx_id, contract_aid, topic0_sig, log_index, log_rlp) VALUES
  (5801, 400, 1401, 2,  'aaCf0001', 0, '\x00'), -- ArtAuctionConfigured
  (5802, 400, 1401, 2,  'aaOb0001', 1, '\x00'), -- ArtAuctionOpeningBidChanged
  (5803, 400, 1401, 2,  'czFd0001', 2, '\x00'), -- ChaosZeroCycleFunded (cycle 0)
  (5804, 401, 1402, 2,  'aaMt0001', 0, '\x00'), -- ArtAuctionNftsMinted (round 0)
  (5805, 401, 1402, 34, 'aaBr0001', 1, '\x00'), -- AuctionBatchRegistered
  (5806, 402, 1403, 34, 'aaBp0001', 0, '\x00'), -- BidPlaced carol lot 101
  (5807, 403, 1404, 34, 'aaBp0001', 0, '\x00'), -- BidPlaced dave lot 101
  (5808, 403, 1404, 34, 'aaRc0001', 1, '\x00'), -- RefundCredited carol
  (5809, 404, 1405, 34, 'aaRw0001', 0, '\x00'), -- RefundWithdrawn carol
  (5810, 405, 1406, 34, 'aaBp0001', 0, '\x00'), -- BidPlaced dave self-raise lot 101
  (5811, 406, 1407, 34, 'aaBp0001', 0, '\x00'), -- BidPlaced alice lot 102
  (5812, 407, 1408, 34, 'aaBp0001', 0, '\x00'), -- BidPlaced bob lot 102 (anti-snipe)
  (5813, 407, 1408, 34, 'aaRc0001', 1, '\x00'), -- RefundCredited alice
  (5814, 408, 1409, 34, 'aaSt0001', 0, '\x00'), -- AuctionSettled lot 101
  (5815, 409, 1410, 34, 'aaDl0001', 0, '\x00'), -- AuctionNftDelivered lot 101
  (5816, 410, 1411, 34, 'aaPf0001', 0, '\x00'), -- AuctionProceedsForwarded lot 101
  (5817, 411, 1412, 34, 'aaSt0001', 0, '\x00'), -- AuctionSettled lot 102
  (5818, 412, 1413, 34, 'aaDl0001', 0, '\x00'), -- AuctionNftDelivered lot 102
  (5819, 413, 1414, 34, 'aaPf0001', 0, '\x00'), -- AuctionProceedsForwarded lot 102
  (5820, 414, 1415, 34, 'aaSf0001', 0, '\x00'); -- AuctionSurplusForwarded

-- The eight custody mints of the claim transaction (NftMinted + ERC721
-- Transfer per lot, log_index continuing after the batch registration).
INSERT INTO evt_log(id, block_num, tx_id, contract_aid, topic0_sig, log_index, log_rlp)
SELECT 5820 + i*2 - 1, 401, 1402, 3, 'mt000001', i*2, '\x00' FROM generate_series(1, 8) AS i;
INSERT INTO evt_log(id, block_num, tx_id, contract_aid, topic0_sig, log_index, log_rlp)
SELECT 5820 + i*2, 401, 1402, 3, 't7000001', i*2 + 1, '\x00' FROM generate_series(1, 8) AS i;

-- ---------------------------------------------------------------------------
-- Game-side V4 announcements (contract_aid 2 = the game proxy)
-- ---------------------------------------------------------------------------
INSERT INTO cg_art_auction_configured(evtlog_id, block_num, tx_id, time_stamp, contract_aid, art_auction_aid) VALUES
  (5801, 400, 1401, TO_TIMESTAMP(1767300000), 2, 34);

INSERT INTO cg_adm_art_auction_opening_bid(evtlog_id, block_num, tx_id, time_stamp, contract_aid, opening_bid) VALUES
  (5802, 400, 1401, TO_TIMESTAMP(1767300000), 2, 1000000000000000); -- 0.001 ETH

INSERT INTO cg_chaos_zero_cycle_funded(evtlog_id, block_num, tx_id, time_stamp, contract_aid, market_aid, cycle, amount, cumulative_amount) VALUES
  (5803, 400, 1401, TO_TIMESTAMP(1767300000), 2, 31, 0, 8000000000000000000000, 8000000000000000000000); -- 8000 CST

INSERT INTO cg_art_auction_nfts_minted(evtlog_id, block_num, tx_id, time_stamp, contract_aid, round_num, art_auction_aid, first_nft_id, num_nfts) VALUES
  (5804, 401, 1402, TO_TIMESTAMP(1767303600), 2, 0, 34, 100, 8);

-- Lots 100..107 are minted into the auction contract's custody (Section K:
-- "auction lots minted into the auction contract's custody").
INSERT INTO cg_mint_event(evtlog_id, block_num, tx_id, time_stamp, contract_aid, owner_aid, token_id, cur_owner_aid, round_num, seed)
SELECT 5820 + i*2 - 1, 401, 1402, TO_TIMESTAMP(1767303600), 3, 34, 99 + i, 34, 0,
       'seed00000000000000000000000000000000000000000000000000000001' || LPAD((99 + i)::TEXT, 2, '0')
FROM generate_series(1, 8) AS i;

INSERT INTO cg_erc721_transfer(evtlog_id, block_num, tx_id, time_stamp, contract_aid, token_id, from_aid, to_aid, otype)
SELECT 5820 + i*2, 401, 1402, TO_TIMESTAMP(1767303600), 3, 99 + i, 1, 34, 1
FROM generate_series(1, 8) AS i;

-- ---------------------------------------------------------------------------
-- Auction-contract events (contract_aid 34)
-- ---------------------------------------------------------------------------
INSERT INTO cg_art_auction_batch(evtlog_id, block_num, tx_id, time_stamp, contract_aid, round_num, first_nft_id, num_nfts, eligible_at, opening_bid) VALUES
  (5805, 401, 1402, TO_TIMESTAMP(1767303600), 34, 0, 100, 8, TO_TIMESTAMP(1767908400), 1000000000000000); -- eligible 7 days later

-- Lot 101: carol 0.001 -> dave 0.002 (carol refunded) -> dave 0.003 (self-
-- raise, pays the 0.001 difference). Lot 102: alice 0.001 -> bob 0.002 with
-- 300 s left (close extended to now + 10 minutes).
INSERT INTO cg_art_auction_bid(evtlog_id, block_num, tx_id, time_stamp, contract_aid, nft_id, round_num, bidder_aid, amount, eth_paid, end_at) VALUES
  (5806, 402, 1403, TO_TIMESTAMP(1767909000), 34, 101, 0, 23, 1000000000000000, 1000000000000000, TO_TIMESTAMP(1768081800)), -- carol; close = now + 48 h
  (5807, 403, 1404, TO_TIMESTAMP(1767912600), 34, 101, 0, 24, 2000000000000000, 2000000000000000, TO_TIMESTAMP(1768081800)), -- dave dethrones carol
  (5810, 405, 1406, TO_TIMESTAMP(1767919800), 34, 101, 0, 24, 3000000000000000, 1000000000000000, TO_TIMESTAMP(1768081800)), -- dave raises himself
  (5811, 406, 1407, TO_TIMESTAMP(1767923400), 34, 102, 0, 21, 1000000000000000, 1000000000000000, TO_TIMESTAMP(1768096200)), -- alice; close = now + 48 h
  (5812, 407, 1408, TO_TIMESTAMP(1768095900), 34, 102, 0, 22, 2000000000000000, 2000000000000000, TO_TIMESTAMP(1768096500)); -- bob snipes; close = now + 10 min

INSERT INTO cg_art_auction_refund_credited(evtlog_id, block_num, tx_id, time_stamp, contract_aid, bidder_aid, nft_id, amount) VALUES
  (5808, 403, 1404, TO_TIMESTAMP(1767912600), 34, 23, 101, 1000000000000000), -- carol, same tx as dave's outbid
  (5813, 407, 1408, TO_TIMESTAMP(1768095900), 34, 21, 102, 1000000000000000); -- alice, same tx as bob's snipe (never withdrawn)

INSERT INTO cg_art_auction_refund_withdrawn(evtlog_id, block_num, tx_id, time_stamp, contract_aid, bidder_aid, recipient_aid, amount) VALUES
  (5809, 404, 1405, TO_TIMESTAMP(1767916200), 34, 23, 23, 1000000000000000); -- carol empties her balance

INSERT INTO cg_art_auction_settled(evtlog_id, block_num, tx_id, time_stamp, contract_aid, nft_id, round_num, winner_aid, amount) VALUES
  (5814, 408, 1409, TO_TIMESTAMP(1768099200), 34, 101, 0, 24, 3000000000000000), -- dave (close was 1768081800)
  (5817, 411, 1412, TO_TIMESTAMP(1768110000), 34, 102, 0, 22, 2000000000000000); -- bob (extended close was 1768096500)

INSERT INTO cg_art_auction_nft_delivered(evtlog_id, block_num, tx_id, time_stamp, contract_aid, nft_id, winner_aid, recipient_aid) VALUES
  (5815, 409, 1410, TO_TIMESTAMP(1768102800), 34, 101, 24, 25), -- dave directs lot 101 to emma
  (5818, 412, 1413, TO_TIMESTAMP(1768113600), 34, 102, 22, 22); -- bob keeps lot 102

INSERT INTO cg_art_auction_proceeds(evtlog_id, block_num, tx_id, time_stamp, contract_aid, nft_id, round_num, amount) VALUES
  (5816, 410, 1411, TO_TIMESTAMP(1768106400), 34, 101, 0, 3000000000000000),
  (5819, 413, 1414, TO_TIMESTAMP(1768117200), 34, 102, 0, 2000000000000000);

INSERT INTO cg_art_auction_surplus(evtlog_id, block_num, tx_id, time_stamp, contract_aid, amount) VALUES
  (5820, 414, 1415, TO_TIMESTAMP(1768120800), 34, 500000000000000); -- 0.0005 ETH forced in

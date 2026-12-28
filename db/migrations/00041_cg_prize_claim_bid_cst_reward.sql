-- +goose Up
-- Cosmic Signature V4 (in development): the V4 upgrade reshapes
-- MainPrizeClaimed — the last bidder's bid CST reward, which V1-V3 minted
-- per bid, accrues from the last bid until the claim and is minted inside
-- claimMainPrize(), reported by a new bidCstRewardAmount event field (and a
-- new topic hash). NULL on V1-V3 rows, where the event carries no such
-- field; note the reward's recipient is the round's last bidder, who can
-- differ from winner_aid when the claim timed out to someone else.
ALTER TABLE cg_prize_claim ADD COLUMN bid_cst_reward DECIMAL;

-- +goose Down
ALTER TABLE cg_prize_claim DROP COLUMN bid_cst_reward;

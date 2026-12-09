package cosmicgame

// API record types for the V4 art-auction tables (cg_art_auction_*). Big
// numbers travel as wei alongside a /1e18 float, matching the other API
// lists. AuctionEventRow mirrors the chaoszero EventRow convention: the
// shared provenance columns every per-event list starts with.

// AuctionEventRow is the shared leading part of every art-auction record.
type AuctionEventRow struct {
	RecordId  int64
	EvtLogId  int64
	BlockNum  int64
	TxId      int64
	TxHash    string
	TimeStamp int64
	DateTime  string
}

// ApiAuctionBatch is one AuctionBatchRegistered event: a round's NFTs
// entering the auction with fixed terms.
type ApiAuctionBatch struct {
	AuctionEventRow
	RoundNum      int64
	FirstNftId    int64
	NumNfts       int64
	EligibleAt    int64
	EligibleDate  string
	OpeningBid    string
	OpeningBidEth float64
}

// ApiAuctionBid is one AuctionBidPlaced event. EthPaid is the actual
// msg.value (a leading bidder raising their own bid pays the difference).
type ApiAuctionBid struct {
	AuctionEventRow
	NftId      int64
	RoundNum   int64
	BidderAddr string
	Amount     string
	AmountEth  float64
	EthPaid    string
	EthPaidEth float64
	EndAt      int64
	EndDate    string
}

// ApiAuctionSettled is one AuctionSettled event: the auction concluded at
// Amount for WinnerAddr.
type ApiAuctionSettled struct {
	AuctionEventRow
	NftId      int64
	RoundNum   int64
	WinnerAddr string
	Amount     string
	AmountEth  float64
}

// ApiAuctionDelivered is one AuctionNftClaimed event: the winner collected
// the NFT (possibly to a different recipient).
type ApiAuctionDelivered struct {
	AuctionEventRow
	NftId         int64
	WinnerAddr    string
	RecipientAddr string
}

// ApiAuctionRefundCredited is one RefundCredited event: an outbid bidder's
// ETH became withdrawable credit.
type ApiAuctionRefundCredited struct {
	AuctionEventRow
	NftId      int64
	BidderAddr string
	Amount     string
	AmountEth  float64
	// Withdrawn reports whether this credit has since left the contract:
	// withdrawRefund always empties the bidder's whole balance, so a credit
	// is withdrawn exactly when the same bidder has a later RefundWithdrawn
	// event, and still held by the contract otherwise.
	Withdrawn bool
}

// ApiAuctionRefundWithdrawn is one RefundWithdrawn event.
type ApiAuctionRefundWithdrawn struct {
	AuctionEventRow
	BidderAddr    string
	RecipientAddr string
	Amount        string
	AmountEth     float64
}

// ApiAuctionProceeds is one AuctionProceedsForwarded event: a settled
// auction's ETH sent onward to the game.
type ApiAuctionProceeds struct {
	AuctionEventRow
	NftId     int64
	RoundNum  int64
	Amount    string
	AmountEth float64
}

// ApiAuctionMinted is one ArtAuctionNftsMinted game event: the game minting
// a round's batch directly to the auction contract.
type ApiAuctionMinted struct {
	AuctionEventRow
	RoundNum       int64
	ArtAuctionAddr string
	FirstNftId     int64
	NumNfts        int64
}

// ApiAuctionConfigured is one ArtAuctionConfigured game event.
type ApiAuctionConfigured struct {
	AuctionEventRow
	ArtAuctionAddr string
}

// ApiAuctionSurplus is one SurplusReceived auction event.
type ApiAuctionSurplus struct {
	AuctionEventRow
	Amount    string
	AmountEth float64
}

// ApiAuctionBidInfo is one auction bid in its lot context: position in the
// lot's bid sequence, the offer it raised, the offer that outbid it (when
// one exists), the refund credit the outbidding transaction booked for this
// bidder, and the lot's conclusion once settled. Prev/Outbid/Refund/Winner
// fields are zero-valued where the corresponding event does not exist.
type ApiAuctionBidInfo struct {
	ApiAuctionBid
	BidPosition     int64 // 1-based within the lot's bid sequence
	TotalBids       int64 // bids recorded for the lot so far
	IsLeading       bool  // latest bid on the lot (holds the escrow)
	PrevBidderAddr  string
	PrevAmount      string
	PrevAmountEth   float64
	OutbidByAddr    string
	OutbidAmount    string
	OutbidAmountEth float64
	OutbidEvtLogId  int64
	RefundAmount    string // credited to this bidder when outbid (same tx)
	RefundAmountEth float64
	Settled         bool
	WinnerAddr      string
	WinAmount       string
	WinAmountEth    float64
	IsWinningBid    bool // settled with this bid recorded as the conclusion
}

// ApiAuctionLotInfo aggregates one lot's whole lifecycle — the auction
// counterpart of the game's round info. A lot exists once a registered
// batch covers its NFT id; every later section is zero-valued until the
// corresponding event arrives (no bids yet, not settled, not delivered,
// proceeds not forwarded).
type ApiAuctionLotInfo struct {
	NftId    int64
	RoundNum int64

	// Terms of the batch the lot was registered under.
	BatchRecordId int64
	FirstNftId    int64
	NumNfts       int64
	EligibleAt    int64 // bidding opens
	EligibleDate  string
	OpeningBid    string
	OpeningBidEth float64

	// Bidding so far.
	NumBids           int64
	UniquePatrons     int64
	FirstBidAt        int64
	FirstBidDate      string
	EndAt             int64 // deadline after the latest anti-sniping extension
	EndDate           string
	LeadingEvtLogId   int64
	LeadingBidderAddr string
	LeadingAmount     string // the escrow the contract holds for the lot
	LeadingAmountEth  float64

	// Outbid refunds booked against this lot.
	NumRefunds      int64
	RefundsTotal    string
	RefundsTotalEth float64

	// Conclusion.
	Settled      bool
	SettledAt    int64
	SettledDate  string
	WinnerAddr   string
	WinAmount    string
	WinAmountEth float64

	Delivered              bool
	DeliveredAt            int64
	DeliveredDate          string
	DeliveredRecipientAddr string

	ProceedsForwarded bool
	ProceedsAmount    string
	ProceedsAmountEth float64
}

// ApiAuctionUserInfo summarizes one address's art-auction activity — the
// auction counterpart of the game's user info. RefundBalance is credits
// minus withdrawals: what withdrawRefund would pay out right now
// (withdrawals always empty the whole balance).
type ApiAuctionUserInfo struct {
	UserAddr string

	NumBids        int64
	NumLotsBid     int64 // distinct lots the user offered on
	NumLotsLeading int64 // unsettled lots where the user holds the leading offer
	NumLotsWon     int64
	NumDelivered   int64 // won NFTs already collected

	TotalEthPaid     string // ETH actually sent with bids (self-raises pay the difference)
	TotalEthPaidEth  float64
	WinningsTotal    string // settlement amounts of lots won
	WinningsTotalEth float64

	NumRefundsCredited       int64
	RefundsCreditedTotal     string
	RefundsCreditedTotalEth  float64
	NumRefundsWithdrawn      int64
	RefundsWithdrawnTotal    string
	RefundsWithdrawnTotalEth float64
	RefundBalance            string // currently withdrawable
	RefundBalanceEth         float64
}

// V4 art-auction explorer pages: the route table and the sidebar groups.
// The auction sells each extra Signature of a finalized round individually
// (English auction, 48h from the first bid); the pages mirror the
// cg_art_auction_* tables via /api/cosmicgame/art_auction endpoints.
package main

// artAuctionPages maps the art-auction explorer routes to templates and API
// paths (API server module internal/api/cosmicgame).
var artAuctionPages = []page{
	{"GET /cosmicsignature/art_auction/batches/list", "cosmicsignature/aa_batches.html", "/api/cosmicgame/art_auction/batches/list/0/200"},
	{"GET /cosmicsignature/art_auction/batches/list/{offset}/{limit}", "cosmicsignature/aa_batches.html", "/api/cosmicgame/art_auction/batches/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/bids/list", "cosmicsignature/aa_bids.html", "/api/cosmicgame/art_auction/bids/list/0/200"},
	{"GET /cosmicsignature/art_auction/bids/list/{offset}/{limit}", "cosmicsignature/aa_bids.html", "/api/cosmicgame/art_auction/bids/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/bids/by_nft/{nft_id}", "cosmicsignature/aa_bids.html", "/api/cosmicgame/art_auction/bids/by_nft/{nft_id}"},
	{"GET /cosmicsignature/art_auction/bid/info/{evtlog_id}", "cosmicsignature/aa_bid_info.html", "/api/cosmicgame/art_auction/bid/info/{evtlog_id}"},
	{"GET /cosmicsignature/art_auction/bids/by_user/{user_addr}", "cosmicsignature/aa_bids.html", "/api/cosmicgame/art_auction/bids/by_user/{user_addr}/0/200"},
	{"GET /cosmicsignature/art_auction/bids/by_user/{user_addr}/{offset}/{limit}", "cosmicsignature/aa_bids.html", "/api/cosmicgame/art_auction/bids/by_user/{user_addr}/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/settlements/list", "cosmicsignature/aa_settlements.html", "/api/cosmicgame/art_auction/settlements/list/0/200"},
	{"GET /cosmicsignature/art_auction/settlements/list/{offset}/{limit}", "cosmicsignature/aa_settlements.html", "/api/cosmicgame/art_auction/settlements/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/deliveries/list", "cosmicsignature/aa_deliveries.html", "/api/cosmicgame/art_auction/deliveries/list/0/200"},
	{"GET /cosmicsignature/art_auction/deliveries/list/{offset}/{limit}", "cosmicsignature/aa_deliveries.html", "/api/cosmicgame/art_auction/deliveries/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/refunds/credited/list", "cosmicsignature/aa_refunds_credited.html", "/api/cosmicgame/art_auction/refunds/credited/list/0/200"},
	{"GET /cosmicsignature/art_auction/refunds/credited/list/{offset}/{limit}", "cosmicsignature/aa_refunds_credited.html", "/api/cosmicgame/art_auction/refunds/credited/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/refunds/credited/by_user/{user_addr}", "cosmicsignature/aa_refunds_credited.html", "/api/cosmicgame/art_auction/refunds/credited/by_user/{user_addr}/0/200"},
	{"GET /cosmicsignature/art_auction/refunds/credited/by_user/{user_addr}/{offset}/{limit}", "cosmicsignature/aa_refunds_credited.html", "/api/cosmicgame/art_auction/refunds/credited/by_user/{user_addr}/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/refunds/withdrawn/list", "cosmicsignature/aa_refunds_withdrawn.html", "/api/cosmicgame/art_auction/refunds/withdrawn/list/0/200"},
	{"GET /cosmicsignature/art_auction/refunds/withdrawn/list/{offset}/{limit}", "cosmicsignature/aa_refunds_withdrawn.html", "/api/cosmicgame/art_auction/refunds/withdrawn/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/proceeds/list", "cosmicsignature/aa_proceeds.html", "/api/cosmicgame/art_auction/proceeds/list/0/200"},
	{"GET /cosmicsignature/art_auction/proceeds/list/{offset}/{limit}", "cosmicsignature/aa_proceeds.html", "/api/cosmicgame/art_auction/proceeds/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/minted/list", "cosmicsignature/aa_minted.html", "/api/cosmicgame/art_auction/minted/list/0/200"},
	{"GET /cosmicsignature/art_auction/minted/list/{offset}/{limit}", "cosmicsignature/aa_minted.html", "/api/cosmicgame/art_auction/minted/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/configured/list", "cosmicsignature/aa_configured.html", "/api/cosmicgame/art_auction/configured/list/0/200"},
	{"GET /cosmicsignature/art_auction/configured/list/{offset}/{limit}", "cosmicsignature/aa_configured.html", "/api/cosmicgame/art_auction/configured/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/surplus/list", "cosmicsignature/aa_surplus.html", "/api/cosmicgame/art_auction/surplus/list/0/200"},
	{"GET /cosmicsignature/art_auction/surplus/list/{offset}/{limit}", "cosmicsignature/aa_surplus.html", "/api/cosmicgame/art_auction/surplus/list/{offset}/{limit}"},
	{"GET /cosmicsignature/art_auction/lot/info/{nft_id}", "cosmicsignature/aa_lot_info.html", "/api/cosmicgame/art_auction/lot/info/{nft_id}"},
	{"GET /cosmicsignature/art_auction/user/info/{user_addr}", "cosmicsignature/aa_user_info.html", "/api/cosmicgame/art_auction/user/info/{user_addr}"},
}

// artAuctionNav are the sidebar groups appended to cgNav.
var artAuctionNav = []navGroup{
	{Title: "Art auction (V4)", Items: []navItem{
		{"Batches", "/cosmicsignature/art_auction/batches/list"},
		{"Bids", "/cosmicsignature/art_auction/bids/list"},
		{"Settlements", "/cosmicsignature/art_auction/settlements/list"},
		{"NFT deliveries", "/cosmicsignature/art_auction/deliveries/list"},
		{"Refund credits", "/cosmicsignature/art_auction/refunds/credited/list"},
		{"Refund withdrawals", "/cosmicsignature/art_auction/refunds/withdrawn/list"},
		{"Proceeds forwarded", "/cosmicsignature/art_auction/proceeds/list"},
		{"Minted batches (game)", "/cosmicsignature/art_auction/minted/list"},
		{"Configured (admin)", "/cosmicsignature/art_auction/configured/list"},
		{"Surplus received", "/cosmicsignature/art_auction/surplus/list"},
	}},
	{Title: "Art auction by NFT", Param: "nft_id", Hint: "NFT id", Items: []navItem{
		{"Lot info", "/cosmicsignature/art_auction/lot/info/{nft_id}"},
		{"Bid history", "/cosmicsignature/art_auction/bids/by_nft/{nft_id}"},
	}},
	{Title: "Art auction by bid", Param: "evtlog_id", Hint: "Event log id", Items: []navItem{
		{"Bid info", "/cosmicsignature/art_auction/bid/info/{evtlog_id}"},
	}},
	{Title: "Art auction by user", Param: "user_addr", Hint: "0x address", Items: []navItem{
		{"User summary", "/cosmicsignature/art_auction/user/info/{user_addr}"},
		{"Bids", "/cosmicsignature/art_auction/bids/by_user/{user_addr}"},
		{"Refund credits", "/cosmicsignature/art_auction/refunds/credited/by_user/{user_addr}"},
	}},
}

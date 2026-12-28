package cosmicgame

import (
	ethcommon "github.com/ethereum/go-ethereum/common"
)

// Topic-hash constants for every CosmicGame-family event the ETL dispatches.
// Hand-maintained against the generated ABIs; TestRegistryConstantsMatchABIEventIDs
// pins each constant to its ABI-derived event ID so regeneration cannot
// silently retire a dispatch, and TestLegacyConstantsHaveNoABIEvent documents
// the raw-decoded events no current ABI defines.
const (
	TopicPrizeClaimEvent         = "8c551ec2b6f186753e27f1cf46f84b57f4f83f721e8c1e6170ae512845ced591" // ICosmicSignatureGame.sol:MainPrizeClaimed (V1/V2)
	TopicPrizeClaimEventV3       = "9314e78538382a9fc6cd54cee107c8a7721d172c43b2e48c2e7a51f200fc3788" // IMainPrize2V3.sol:MainPrizeClaimed
	TopicBidEvent                = "bcb004d688d0951e50c218ded0d0d574bde915630e29b92987b1f2eab9556549" // IBidding.sol:BidPlaced (legacy)
	TopicBidEventV2              = "1d1f406c89e99504a7222aaba50bf96b9f91f522ebc6ea825255145919e102ec" // IBiddingV2.sol:BidPlaced; both topics handled in parallel
	TopicEthDonatedEvent         = "e32cacf203d00685e2b4d8b0a90e7cd8f3f8a208fdf116f4bb36abe08b7d548e" // IEthDonations.sol:EthDonated
	TopicEthDonatedWIEvent       = "a08049565b10d44a06dca9bf05685b39bc370352043c5a003e8d35d45ebdc53f" // IEthDonations.sol:EthDonatedWithInfo
	TopicDonationReceivedEvent   = "264f630d9efa0d07053a31163641d9fcc0adafc9d9e76f1c37c2ce3a558d2c52" // ICharityWallet.sol:DonationReceived
	TopicDonationSentEvent       = "1222634ba80f397fa40371bab63974e6f97da8200777ec79e731c69bb6a2351d" // ICharityWallet.sol:DonationSent
	TopicCharityReceiverChanged  = "1c7efd98583e33a9cc6adff48a97abdaaf43e5c9e918d5ec3e75e93e1dafcf6c" // ICharityWallet.sol:CharityAddressChanged
	TopicCharityWalletChanged    = "1c7efd98583e33a9cc6adff48a97abdaaf43e5c9e918d5ec3e75e93e1dafcf6c" // ISystemEvents.sol:CharityAddressChanged
	TopicTokenNameEvent          = "a14cfb0fe69c0b55eaaa4d9400bdba2a72e1860cade89c2a8a055e6cfde8936d" // #nosec G101 -- event signature hash, not a credential; ICosmicSignatureNft.sol:NftNameChanged
	TopicMintEvent               = "c2115f21464937bfdcd1560f96f0e20b70e88accbdcd1069084c80c8797ef106" // ICosmicSignatureNft.sol:NftMinted
	TopicNftEthDonatedEvent      = "b12e72bab0c2a8fe98175a3c02792645ebdf65d37cf3983517e6d1c5ab842e23" // IPrizesWallet.sol:NftDonated
	TopicERC20Donated            = "3f94f6171c96ab491d8c268f80da5e460b148878065711a0bb099bbc297615af" // IPrizesWallet.sol:TokenDonated
	TopicDonatedTokenClaimed     = "af1adae2e1e983ca738335dc2e37194114142793f394ac934a45ea632a8a5bd0" // #nosec G101 -- event signature hash, not a credential; IPrizesWallet.sol:DonatedTokenClaimed
	TopicDonatedNftClaimed       = "03c2b6e01c9ca39e4073132f279b61b987d41a82b08cea3dd4a2fabc37067ac3" // IPrizesWallet.sol:DonatedNftClaimed
	TopicEthPrizeDepositEvent    = "8e369548f9ef214c7c1823c098a23763321fd761ac5cf78958e1db1b3648e7a2" // IPrizesWallet.sol:EthReceived
	TopicEthPrizeWithdrawalEvent = "172b54ba94575dba1c8dda35e4a6f6a0f761efe5c5416227b34c7c7632a673d4" // IPrizesWallet.sol:EthWithdrawn
	TopicRaffleEthPrizeEvent     = "9c62e2cb8cbd10bf3b8a5760977d719fc3475fa67cb7ef9d2e1701f275e885c4" // ICosmicSignatureGame.sol:RaffleWinnerBidderEthPrizeAllocated
	TopicRaffleNftPrizeEvent     = "27c21fe4cea1a3367aa491829dd4dd824296c00910626150464cba8ea5ebb3f4" // ICosmicSignatureGame.sol:RaffleWinnerPrizePaid
	TopicEndurancePrizeEvent     = "838ec9dd2530548892bff113f5ffb0138d2efc63c7f59bb6571e8c923b631260" // ICosmicSignatureGame.sol:EnduranceChampionPrizePaid
	TopicLastcstBidderPrizeEvent = "3901b6430c99dc290ee88ff84c4de6091ad7eac335b58e92ef5cbb0793abf4f6" // ICosmicSignatureGame.sol:LastCstBidderPrizePaid
	TopicChronoWarriorPrizeEvent = "aa858ae20a26d00a9ea528972d537e68a51a0744226d9ea1fc9b22492dc282a5" // ICosmicSignatureGame.sol:ChronoWarriorPrizePaid
	TopicTransferEvt             = "ddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef" // IERC721.sol:Transfer
	TopicCstNftStakedEvent       = "e09cd972bcd125457d8f8a684b2b67ec513fbb7f770001bbebd7c22b41ad9da8" // IStakingWalletNftBase.sol:NftStaked
	TopicRwalkNftStakedEvent     = "62773741191803b5cec48480156933243e422a1fb1ea9967dab3ee30df2da95f" // IStakingWalletNftBase.sol:NftStaked
	TopicNftUnstakedRwalk        = "08e7047cd3ef25f4a72589ed1d73eb0af1ca8a5957f9539e126dff45870979cc" // IStakingWalletNftBase.sol:NftUnstaked
	TopicNftUnstakedCst          = "ec478a78e4e3931ff728a54eeb6875304c891fa5fa253337b60d37fdc5e1feaf" // IStakingWalletNftBase.sol:NftUnstaked
	TopicStakingEthDepositEvent  = "26726e1a40953e6b9e06e1c1a1f53422299c7e00d2cc5d986bd4723796ca4588" // IStakingWalletCosmicSignatureNft.sol:EthDepositReceived
	TopicFundTransferErr         = "154fb6c686c977314af35b730a16b83facda5265b2abec7237c730f63e42215a" // ICosmicSignatureErrors.sol:FundTransferFailed
	TopicERC20TransferErr        = "f7fce645f12ae266a329c431e96ebea892316a1415809056621ffeea04efd4ab" // ICosmicSignatureErrors.sol:ERC20TransferFailed
	TopicFirstBidEvent           = "028a52641badd593b7f30072734c0b97e449213f55b5c3663756427340accd3c" // ICosmicSignatureGame.sol:FirstBidPlacedInRound

	// Admin events.

	TopicProxyUpgraded                                    = "bc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b" // IERC1967.sol:Upgraded
	TopicAdminChanged                                     = "7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f" // IERC1967.sol:AdminChanged
	TopicTreasurerChanged                                 = "df73fc12cc071a4834f7ba0e7c6cfe7d23e98866e191ec9e86e6e61614d9e50e" // IMarketingWallet.sol:TreasurerAddressChanged
	TopicInitialized                                      = "c7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2" // Initializable.sol:Initialized
	TopicCharityPercentageChanged                         = "fe65b6d5007c66dadebc5095104ccd672c070f396dfdcfe1ee7f54201b9efa6d" // ISystemEvents.sol:CharityEthDonationAmountPercentageChanged
	TopicPrizePercentageChanged                           = "b5a05ec7911dd5450a7fa4ae54d50d9d83af6e256db8fc76c82edd7b659cf8bc" // ISystemEvents.sol:MainEthPrizeAmountPercentageChanged
	TopicRafflePercentageChanged                          = "bfcd8fb930a57c1598c9760db19c84ec766546c3c9a8565611df8302482bfb17" // ISystemEvents.sol:RaffleTotalEthPrizeAmountForBiddersPercentageChanged
	TopicStakePercentageChanged                           = "9e44c04f534af356419a731b967f3d56bc748b1f3fdbda7a89f4e1a321ade934" // ISystemEvents.sol:CosmicSignatureNftStakingTotalEthRewardAmountPercentageChanged
	TopicChronoPercentageChanged                          = "5581e31f5b8d4b3c45b8ab8bf67e3602ce588b423905eb6ad34bd6bc3c848699" // ISystemEvents.sol:ChronoWarriorEthPrizeAmountPercentageChanged
	TopicNumRaffleEthPrizeEventsBiddingChanged            = "4787028773c8f14bc3b4bc41f43a02329ae41105823287201a34782c530d35fd" // ISystemEvents.sol:NumRaffleEthPrizesForBiddersChanged
	TopicNumRaffleNftPrizeEventsBiddingChanged            = "85d8bf21006916836edd67a5afeed2e891cf876a6c9cd9babf7f42f4b007c24f" // ISystemEvents.sol:NumRaffleCosmicSignatureNftsForBiddersChanged
	TopicNumRaffleNftPrizeEventsStakingRwalkChanged       = "3312247fcf207243294680d9103851c8709e19be3d46ee4b1bff5e12d1c5ca7b" // ISystemEvents.sol:NumRaffleCosmicSignatureNftsForRandomWalkNftStakersChanged
	TopicRwalkAddressChanged                              = "dab38e33e6e11cbb8b085bba9d7426d5e5af01bcc46d2c5957645e4d09e8c49c" // ISystemEvents.sol:RandomWalkNftAddressChanged
	TopicPrizeWalletAddressChanged                        = "b4cecfe1346c94da27291cf5a02969d5fe0b5c36eca49b04fcd60841d28c5e13" // ISystemEvents.sol:PrizesWalletAddressChanged
	TopicStakingWalletCstAddressChanged                   = "4da1815cd654922275d14d2335fd9a0dd0aa6a0d0ff87fb4cc872ebe9704596f" // ISystemEvents.sol:StakingWalletCosmicSignatureNftAddressChanged
	TopicStakingWalletRwalkAddressChanged                 = "bf6e296f85d08cc1ab124aed644bf4b19e4a726a7aea53e3784ab1341738a040" // ISystemEvents.sol:StakingWalletRandomWalkNftAddressChanged
	TopicMarketingAddressChanged                          = "4d03942c29c20d1bccfe551e9d148c917c5a44fb558a4fc60270d8f76fb75f54" // ISystemEvents.sol:MarketingWalletAddressChanged
	TopicCosmicTokenAddressChanged                        = "9b3eda10f1724a2cf9f7dae4ac263c77908df4d00e92f1377b66fc8be37cd8c1" // ISystemEvents.sol:CosmicSignatureTokenAddressChanged
	TopicCosmicSignatureAddressChanged                    = "5bde6238168795ba4e77972a2bdaa5a465f7c9a5d05817f5e8d3fed2e5a4fa60" // ISystemEvents.sol:CosmicSignatureNftAddressChanged
	TopicTimeIncreaseChanged                              = "4636d3e567b27988879babd22e50f49104ca65647933fc1623ff3d4d807438d2" // ISystemEvents.sol:MainPrizeTimeIncrementIncreaseDivisorChanged
	TopicTimeoutClaimprizeChanged                         = "37a332914fac995349420c0419b4423a19dcb762017f691442a0782ce4bf417a" // ISystemEvents.sol:TimeoutDurationToClaimMainPrizeChanged
	TopicTimeoutToWithdrawPrize                           = "8717bb199c6bc4a5dadb21547205f9ef8ec037dda246a5526d6a6471306ea52e" // IPrizesWallet.sol:TimeoutDurationToWithdrawPrizesChanged
	TopicPriceIncreaseChanged                             = "deb71e1d117914859ddde484a9810084d9ee399077d5cd8dcbdf8770d33d8ae4" // ISystemEvents.sol:EthBidPriceIncreaseDivisorChanged
	TopicMainPrizeMicrosecondIncrease                     = "07417920574ce0bdfe987af0575c8793cc73a29d7830760ad459d0e569b5b79b" // ISystemEvents.sol:MainPrizeTimeIncrementInMicroSecondsChanged
	TopicInitialSecondsUntilPrizeChanged                  = "b5edd1f338b34c8f5dd3b1c5cc12f05653c495713c282bf588d34cf14fad0f89" // ISystemEvents.sol:InitialDurationUntilMainPrizeDivisorChanged
	TopicRoundActivationTimeChanged                       = "9a2159c1f277ddd727551baedc6a6c4cba77cc5219c8563ee3b15fb67548d89b" // ISystemManagement.sol:RoundActivationTimeChanged
	TopicEthDutchAuctionDurationDivisorChanged            = "fdf6043c89a5f304289122dcc9f8bd78bb111b5d4f409e2fc2e6c141a1110b79" // ISystemEvents.sol:EthDutchAuctionDurationDivisorChanged
	TopicCstDutchAuctionDurationDivisorChanged            = "c95d03f6c735a9e59c760fdb88e585aafe0a31b5c034fc7838155287ee32212f" // ISystemEvents.sol:CstDutchAuctionDurationDivisorChanged
	TopicEthDutchAuctionEndingPriceDivisorChanged         = "b6f6af60099e44041a78b3561ed029b98bf03fdb0efbbb2eb15e1f3d7d923037" // ISystemEvents.sol:EthDutchAuctionEndingBidPriceDivisorChanged
	TopicMarketingRewardPaid                              = "e2403640ba68fed3a2f88b7557551d1993f84b99bb10ff833f0cf8db0c5e0486" // IMarketingWallet.sol:RewardPaid
	TopicMarketingRewardChanged                           = "2652e6657dd1ed89d7bdcb70f8827cc8449ac4536ebf604dbb2465cdad264020" // ISystemEvents.sol:MarketingWalletCstContributionAmountChanged
	TopicCstRewardForBiddingChanged                       = "70ad04ce09c925ea466a5f603054f310bba5b7484bba77b382aade0bf93b55d0" // ISystemEvents.sol:CstRewardAmountForBiddingChanged
	TopicBidCstRewardAmountChanged                        = "96978b83addd498dff54ab50bf4ed5b62e543d07c7935099eafe180248efe4b4" // ISystemEvents.sol:BidCstRewardAmountChanged
	TopicBidCstRewardAmountMultiplierChanged              = "40b9c59af8c486ccf8c7cc73df5a51e7cc29747ea7d39f99632ecaf9caa2ed1f" // ISystemEventsV2.sol:BidCstRewardAmountMultiplierChanged
	TopicCstDutchAuctionDurationChanged                   = "4abea08c196329c357e3175d011af39a8625be99ef0ba5a0f3547a95534fedb7" // ISystemEventsV2.sol:CstDutchAuctionDurationChanged
	TopicCstDutchAuctionDurationChangeDivisorChanged      = "acbc6b6929088e4b2d043625fa7248e00fb6658a425eb9d9dc8c37b18c7f3e6f" // ISystemEventsV2.sol:CstDutchAuctionDurationChangeDivisorChanged
	TopicRoundLateBidDurationDivisorChanged               = "7acba37d1b2d934e554139ff1d470d2cce50a7b6e56870577249b87564a95a69" // ISystemEventsV3.sol:RoundLateBidDurationDivisorChanged
	TopicRoundLateBidPremiumBaseMultiplierChanged         = "169f25ec19cc5b518dc57adf05bb2d85155b1d6c60767e9f0e3ced18eac0ab77" // ISystemEventsV3.sol:RoundLateBidPricePremiumAmountBaseMultiplierChanged
	TopicRoundLateBidPremiumExponentChanged               = "cb78cca7628d232a9c7beef53b62f7204d9eacb44de85a8f593e6b0bb72a1621" // ISystemEventsV3.sol:RoundLateBidPricePremiumAmountExponentChanged
	TopicCstBidPriceDeclineMultiplierChanged              = "5a7755107bc57392a4597c870f95d2c7cd7802e3e92c8aa549888e0b4a66d19c" // ISystemEventsV3.sol:CstBidPriceDeclineMultiplierChanged
	TopicCstBidPriceDeclineMultiplierChangeDivisorChanged = "dca564eaecef774ca88453bd3a492a26c40497ab897aa02ad10eb030e126c5ce" // ISystemEventsV3.sol:CstBidPriceDeclineMultiplierChangeDivisorChanged
	TopicMainPrizeNumNftsChanged                          = "616bfcaa6490f55f6e57a4deedac1db04d0d6826deb84fad86cc43439bcf3564" // ISystemEventsV3.sol:MainPrizeNumCosmicSignatureNftsChanged
	TopicStaticCstReward                                  = "d95e7f967f9370c11deb15ffbb191b9f2e9795ab0738db5bc72bd2794978f32d" // ISystemEvents.sol:CstPrizeAmountChanged
	TopicMaxMessageLength                                 = "157c413b0549fd4f45aab72b7828304fb2c45dad53de0f1128c5eabf3aaabaf8" // ISystemEvents.sol:BidMessageLengthMaxLimitChanged
	TopicTokenScriptURL                                   = "27e2bd70f498920ee0fd7d8204ae8845b75dc81330e3acafa32946be3503730c" // #nosec G101 -- event signature hash, not a credential; ICosmicSignatureNft.sol:NftGenerationScriptUrlChanged
	TopicBaseURI                                          = "bdfd815215fcee5bb949c941ab489c7ead076a7c8acd3527cd1b50f613ac67e6" // ICosmicSignatureNft.sol:BaseUriChanged
	TopicOwnershipTransferred                             = "8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0" // Ownable.sol:OwnershipTransferred
	TopicStartingCstMinLim                                = "4e8c80fe79d13b8663de9f6981925ae24c498cc07b0ebd4f4789fa78ca17caff" // ISystemEvents.sol:CstDutchAuctionBeginningBidPriceMinLimitChanged
	TopicFundsToCharity                                   = "1222634ba80f397fa40371bab63974e6f97da8200777ec79e731c69bb6a2351d" // ICosmicSignatureEvents.sol:FundsTransferredToCharity
	TopicDelayDurationRound                               = "b0868a729f47ae3829aaafe3ca2975d3db2148553c854112f598be6d91ef0d28" // ISystemManagement.sol:DelayDurationBeforeRoundActivationChanged
	TopicEthBidRefundGasMaxLimitChanged                   = "a787f26546d7eeea63d70fc31736f27ad28329e95982f3bc5a7e0280f497bbf5" // ISystemEvents.sol:EthBidRefundAmountInGasToSwallowMaxLimitChanged
	TopicArbitrumError                                    = "a0f59128cf0144d4891de440cb7fffc98340af3ee8b041d4add05fc0248c392d" // ICosmicSignatureEvents.sol:ArbitrumError

	// V3.1 events (Solidity commits 3bbd92e0/b55f5302): the game's charity
	// transfer failure got a dedicated parameterless-style event, and the
	// generic ArbitrumError(string) was replaced with one event per failing
	// precompile call.

	TopicEthTransferToCharityFailed            = "1b957971c8e544b85ea06a7b3245ce66c403427f5885d4e49009a93a1c6c6348" // CosmicSignatureEvents.sol:EthTransferToCharityFailed
	TopicArbSysArbBlockNumberCallFailed        = "a8d743ae81d09947502807f411c542b10b60869063c5cb96a4024bfdaccff811" // ArbitrumHelpers.sol:ArbSysArbBlockNumberCallFailed
	TopicArbSysArbBlockHashCallFailed          = "de09184d78b110c5942196171c5b8b344f399922de2be886f56a74ab1337041f" // ArbitrumHelpers.sol:ArbSysArbBlockHashCallFailed
	TopicArbGasInfoGetGasBacklogCallFailed     = "20bc709aa4eb4e8757a663b1feadf4235acb2418a324a7348a84a1c166fb33b1" // ArbitrumHelpers.sol:ArbGasInfoGetGasBacklogCallFailed
	TopicArbGasInfoGetL1PricingUnitsCallFailed = "1031a98235b5d0b884fa4bb491d313b7c3add94719cc953bfce9c24abd651791" // ArbitrumHelpers.sol:ArbGasInfoGetL1PricingUnitsSinceUpdateCallFailed

	// Events inherited from OpenZeppelin by the deployed contracts. Every
	// event a platform contract can emit is dispatched (TestEveryABIEventHasHandler).

	TopicApproval             = "8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925" // IERC721.sol / IERC20.sol:Approval (shared topic0; split by source)
	TopicApprovalForAll       = "17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31" // IERC721.sol:ApprovalForAll
	TopicDelegateChanged      = "3134e8a2e6d97e929a7e54011ea5485d7d196dd5f0ba4d4ef95803e8e3fc257f" // IVotes.sol:DelegateChanged
	TopicDelegateVotesChanged = "dec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a724" // IVotes.sol:DelegateVotesChanged
	TopicEIP712DomainChanged  = "0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31" // IERC5267.sol:EIP712DomainChanged

	// CosmicSignatureDao (OpenZeppelin Governor family).

	TopicDaoProposalCreated      = "7d84a6263ae0d98d3329bd7b46bb4e8d6f98cd35a7adb45c274c8b7fd5ebd5e0" // IGovernor.sol:ProposalCreated
	TopicDaoProposalCanceled     = "789cf55be980739dad1d0699b93b58e806b51c9d96619bfa8fe0a28abaa7b30c" // IGovernor.sol:ProposalCanceled
	TopicDaoProposalExecuted     = "712ae1383f79ac853f8d882153778e0260ef8f03b504e2866e0593e04d2b291f" // IGovernor.sol:ProposalExecuted
	TopicDaoProposalQueued       = "9a2e42fd6722813d69113e7d0079d3d940171428df7373df9c7f7617cfda2892" // IGovernor.sol:ProposalQueued
	TopicDaoVoteCast             = "b8e138887d0aa13bab447e82de9d5c1777041ecd21ca36ba824ff1e6c07ddda4" // IGovernor.sol:VoteCast
	TopicDaoVoteCastWithParams   = "e2babfbac5889a709b63bb7f598b324e08bc5a4fb9ec647fb3cbc9ec07eb8712" // IGovernor.sol:VoteCastWithParams
	TopicDaoProposalThresholdSet = "ccb45da8d5717e6c4544694297c4ba5cf151d455c9bb0ed4fc7a38411bc05461" // GovernorSettings.sol:ProposalThresholdSet
	TopicDaoVotingDelaySet       = "c565b045403dc03c2eea82b81a0465edad9e2e7fc4d97e11421c209da93d7a93" // GovernorSettings.sol:VotingDelaySet
	TopicDaoVotingPeriodSet      = "7e3f7f0708a84de9203036abaa450dccc85ad5ff52f78c170f3edb55cf5e8828" // GovernorSettings.sol:VotingPeriodSet
	TopicDaoQuorumNumeratorSet   = "0553476bf02ef2726e8ce5ced78d63e26e602e4a2257b1f559418e24b4633997" // GovernorVotesQuorumFraction.sol:QuorumNumeratorUpdated

	// V4 (in development; pinned against the hand-written fragments in
	// contracts/cosmicgame/v4abi.go until V4 ships).

	// Game proxy (CosmicSignatureGameV4).

	// V4 reshapes MainPrizeClaimed (adds bidCstRewardAmount after
	// cstPrizeAmount) and renames two admin setting events, so each gets a
	// new topic; the V3-era shapes above stay registered for history.
	TopicPrizeClaimEventV4                          = "a3dbd8c2412df63e0a7c2337bdff3481550647b2ad8936b1cc75a60a369b8063" // IMainPrize.sol:MainPrizeClaimed (V4)
	TopicEthDutchAuctionEndingPriceDivisorChangedV4 = "73674350c62b0bab88fb7f9831ada3d22acec42e810108383902dc028c3f5109" // ISystemEvents.sol:EthDutchAuctionEndingPriceDivisorChanged (V4 rename)
	TopicCstDutchAuctionOpeningPriceMinLimitChanged = "84af9ea2b6b27d41f6198e2e2a50f216514762f21a23ddd92854c541f43b09ab" // ISystemEvents.sol:CstDutchAuctionOpeningPriceMinLimitChanged (V4 rename)

	TopicArtAuctionConfigured        = "ad558f714ada7c55a9286f1feda611c5d3c2adf418189ebd0cb705e47e65f6e4" // ICosmicSignatureGameV4.sol:ArtAuctionConfigured
	TopicArtAuctionOpeningBidChanged = "e53481663bc94bcbf68fc5710ea1db611f200778be705c2fc23e1907191a85b5" // ICosmicSignatureGameV4.sol:ArtAuctionOpeningBidChanged
	TopicArtAuctionNftsMinted        = "6bfc00849a0ba73bdf2be0b126c22d5854c1c0a41920f25280c1750f461479aa" // ICosmicSignatureGameV4.sol:ArtAuctionNftsMinted
	TopicChaosZeroCycleFunded        = "2429bfcae32d6e6d5d0ddf22becfb95cd78ef4eb7da8394ee4f51200ed752b5e" // ICosmicSignatureGameV4.sol:ChaosZeroCycleFunded

	// CosmicSignatureArtAuction.

	TopicAuctionBatchRegistered   = "f9b36dae23102f057caa91b20d9647c7fcf3d54e1cadcbe15670193e9d6e6a48" // ICosmicSignatureArtAuction.sol:AuctionBatchRegistered
	TopicAuctionBidPlaced         = "c33f84eb636fee63309cc67c261d1a4e298e245ae7192141c2093e37d83efd69" // ICosmicSignatureArtAuction.sol:AuctionBidPlaced
	TopicAuctionRefundCredited    = "924e4d9b37269b986798e57ca26c42f54b8ef98cbe5ba36729981d49d96d68bf" // ICosmicSignatureArtAuction.sol:AuctionRefundCredited
	TopicAuctionRefundWithdrawn   = "d9b108dc388610b74f575860e0229fe8c94ed847a4183ce8df02e9a1b1594a1f" // ICosmicSignatureArtAuction.sol:AuctionRefundWithdrawn
	TopicAuctionSettled           = "a3f81c0e157dc1e05cb31e254314bbde8e3878d9ff78b10ef6abfe316492bfbe" // ICosmicSignatureArtAuction.sol:AuctionSettled
	TopicAuctionNftDelivered      = "95cb748a59a590d413a7fd46f72865b60d8b63ecaa9fdc24007d937fe6839124" // ICosmicSignatureArtAuction.sol:AuctionNftDelivered
	TopicAuctionProceedsForwarded = "4ba11669a52a3f4354b5a4a4690d391d1ca01e20ecc396b1ed3d0173833aa424" // ICosmicSignatureArtAuction.sol:AuctionProceedsForwarded
	TopicAuctionSurplusForwarded  = "c556a5df46fbb7e67ffc50a4543ea2ac170d39948ad2ad23b07df52e30c84b31" // ICosmicSignatureArtAuction.sol:AuctionSurplusForwarded
)

// topicHash converts one of the topic-hash constants above to a common.Hash
// for handler registration.
func topicHash(hexConst string) ethcommon.Hash {
	return ethcommon.HexToHash("0x" + hexConst)
}

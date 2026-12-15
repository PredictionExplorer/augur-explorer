-- Registers the rehearsal deployment in cg_contracts (run as the cosmicgame user,
-- default database: `psql < register-contracts.sql`).
--
-- Stage-1 deployments are deterministic (fresh node, fixed deployer nonces), so
-- these addresses are the same on every run. If in doubt, compare with the
-- Cosmic-Signature worktree's scripts/rehearsal-report.json;
-- implementation_addr is cosmicSignatureGameV3ImplementationAddress.

INSERT INTO cg_contracts (cosmic_game_addr, cosmic_signature_addr, cosmic_token_addr,
	cosmic_dao_addr, charity_wallet_addr, prizes_wallet_addr, random_walk_addr,
	staking_wallet_cst_addr, staking_wallet_rwalk_addr, marketing_wallet_addr, implementation_addr)
VALUES ('0x9Fc5015413a62cAD539Fd0b82b6681F92612a627','0x693Bc5619152B33b3dC6C61795E9DC46fE9aC694',
	'0xe7Fefe46f458399E38672145b7721F58bD6C8Ea8','0xBc7Eaf1000281666ca098c1034261060cA9FB521',
	'0xB745497ed2D81A28f37AB6D623daC47321Bd7f4A','0xEf3127a385aCf487A673e311261E17696614a83c',
	'0x93D7732000863cfe6Ff6dA5815b52c5FAAfE2041','0x17917cE6De4a6b1fdBe5a46a7dBFf1a278bf0A37',
	'0x410D243E7c894C9476f3B7f606318eDBC6a2c331','0x88d95c3547a0495F7CdBC2F9368C4Db96aD911fb',
	'0x4327cd3BacE5bbceC7DFBb70C6b54BeB197949F1');

#!/usr/bin/env bash
#
# rehearsal.bash — V4-upgrade rehearsal orchestrator (stage 1 of 2).
#
# Starts a FRESH Hardhat node on the rehearsal port and deploys the stack the
# way mainnet got there (V1 from snapshot -> round 0 -> V2 -> V3), leaving the
# game playable on V3. Run it from a Cosmic-Signature worktree checked out at
# the V4 branch (origin/20261109_v4 or later) whose hardhat.config.js
# `hardhat_on_localhost` entry has the rehearsal-only edits:
#
#   url: "http://localhost:8547/", initialDate: "2017-01-01", gas: 30_000_000,
#
# After stage 1, wire up the observers (fresh DB + second ETL/apiserver +
# frontend; see the report file for addresses), play with the V3 game, then run
# stage 2 — the actual upgrade-day dress rehearsal — while everything watches:
#
#   TMPDIR=<printed below> HARDHAT_MODE_CODE=2 ENABLE_HARDHAT_PREPROCESSOR=true \
#   ENABLE_ASSERTS=true ENABLE_SMTCHECKER=1 \
#   npx hardhat run scripts/rehearsal-stage2-upgrade-v4.js --network hardhat_on_localhost
#
# Re-running this script restarts the node (all chain state is lost) and
# performs a brand-new deployment; recreate the rehearsal DB afterwards.

set -u -o pipefail

ScriptDirPath="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RepoDirPath="$(dirname "${ScriptDirPath}")"
cd "${RepoDirPath}" || exit 1

RehearsalPort="${REHEARSAL_PORT:-8547}"
NodeLogFilePath="${REHEARSAL_NODE_LOG:-/tmp/rehearsal-node.log}"

# A fresh TMPDIR per deployment: the OpenZeppelin upgrades manifest in there must
# not describe a previous deployment, or `upgradeProxy` reuses stale addresses.
OzTmpDirPath="$(mktemp -d /tmp/cosmic-rehearsal-oz-XXXXXX)" || exit 1

export HARDHAT_MODE_CODE='2'
export ENABLE_HARDHAT_PREPROCESSOR='true'
export ENABLE_ASSERTS='true'
export ENABLE_SMTCHECKER='1'

echo "==== Stopping any previous rehearsal node on port ${RehearsalPort} ===="
OldPids="$(pgrep -f "hardhat.*node.*--port ${RehearsalPort}" || true)"
for OldPid in ${OldPids}; do
	[ "${OldPid}" != "$$" ] && kill "${OldPid}" 2>/dev/null
done
sleep 2

echo "==== Starting a fresh Hardhat node on port ${RehearsalPort} (log: ${NodeLogFilePath}) ===="
nohup npx hardhat node --port "${RehearsalPort}" > "${NodeLogFilePath}" 2>&1 &
sleep 7
if ! curl -s -X POST -H 'Content-Type: application/json' \
	--data '{"jsonrpc":"2.0","id":1,"method":"eth_chainId","params":[]}' \
	"http://127.0.0.1:${RehearsalPort}" | grep -q '"result"'; then
	echo "Error. The rehearsal node did not come up; see ${NodeLogFilePath}." >&2
	exit 1
fi

echo "==== Stage 1: deploying V1 -> round 0 -> V2 -> V3 ===="
TMPDIR="${OzTmpDirPath}" npx hardhat run scripts/rehearsal-stage1-deploy-v3.js --network hardhat_on_localhost ||
	{ echo 'Error. Stage 1 failed.' >&2; exit 1; }

echo
echo "==== Stage 1 done ===="
echo "Addresses: ${ScriptDirPath}/rehearsal-report.json"
echo "Keep this TMPDIR for stage 2 (the upgrades manifest lives there):"
echo "  TMPDIR=${OzTmpDirPath}"

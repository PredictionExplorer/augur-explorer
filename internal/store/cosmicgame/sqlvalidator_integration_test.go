//go:build integration

package cosmicgame

// Harness for the operational SQL validators (scripts/validate-db.sql,
// scripts/validate-stats.sql). They are psql scripts (meta-commands, \gset,
// temp tables, rollback) that until now only ever ran manually against live
// databases; these tests exec psql so schema drift or a broken check
// surfaces in CI instead of on an operator's console.
//
// Three angles:
//   * both scripts run end-to-end and report OK on a freshly migrated empty
//     schema (catches SQL/column drift against the current migrations);
//   * Section K (art auction) passes on the shared fixture's auction story
//     (the fixture's evt_log rows carry fake topic signatures, so Section
//     C's topic reconciliation legitimately fails there — the assertion is
//     scoped to K rows, not the overall exit);
//   * a violated Section K invariant is actually caught (mutation runs on a
//     dedicated scratch database, never the shared one).

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PredictionExplorer/augur-explorer/internal/testdb"
	"github.com/PredictionExplorer/augur-explorer/internal/testfixtures"
)

// psqlConnString strips the pgx-only timezone parameter the test databases
// carry; libpq rejects it.
func psqlConnString(conn string) string {
	if u, err := url.Parse(conn); err == nil && u.Scheme != "" {
		q := u.Query()
		q.Del("timezone")
		u.RawQuery = q.Encode()
		return u.String()
	}
	var kept []string
	for _, tok := range strings.Fields(conn) {
		if !strings.HasPrefix(tok, "timezone=") {
			kept = append(kept, tok)
		}
	}
	return strings.Join(kept, " ")
}

// runValidator executes one validator script against connString and returns
// the combined output plus whether psql exited zero.
func runValidator(t *testing.T, script, connString string) (string, bool) {
	t.Helper()
	path := filepath.Join("..", "..", "..", "scripts", script)
	out, err := exec.Command("psql", psqlConnString(connString), "-X", "-f", path).CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("running psql: %v\n%s", err, out)
		}
		return string(out), false
	}
	return string(out), true
}

func requirePsql(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("psql"); err != nil {
		t.Skip("psql not installed; skipping SQL-validator harness")
	}
}

// sectionKLines returns the per-check result lines of Section K.
func sectionKLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "K. art auction") {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	return lines
}

// TestSQLValidatorsCleanOnEmptySchema proves both scripts execute end-to-end
// against the current migrations: every section runs (the v4 tables exist,
// so schema detection enables Section K and the auction shims) and an empty
// database validates OK.
func TestSQLValidatorsCleanOnEmptySchema(t *testing.T) {
	requirePsql(t)
	if errSetupSkip != nil {
		t.Skipf("skipping: %v", errSetupSkip)
	}
	ctx := context.Background()
	db, stop, err := testdb.Start(ctx)
	if err != nil {
		t.Fatalf("starting scratch database: %v", err)
	}
	defer stop()

	out, ok := runValidator(t, "validate-db.sql", db.ConnString)
	if !ok || !strings.Contains(out, "VALIDATION OK") {
		t.Errorf("validate-db.sql on an empty schema: ok=%v\n%s", ok, out)
	}
	if len(sectionKLines(out)) == 0 {
		t.Error("validate-db.sql did not run Section K (v4 schema not detected?)")
	}

	out, ok = runValidator(t, "validate-stats.sql", db.ConnString)
	if !ok || !strings.Contains(out, "STATS VALIDATION OK") {
		t.Errorf("validate-stats.sql on an empty schema: ok=%v\n%s", ok, out)
	}
}

var failLine = regexp.MustCompile(`^FAIL\s*\|`)

// TestValidateDbSectionKPassesOnFixture runs the mechanics validator against
// the shared fixture database: the 05_artauction.sql story must satisfy all
// of Section K's invariants (every K row PASS). The overall exit is not
// asserted — the fixture's synthetic topic signatures legitimately trip the
// topic-reconciliation section.
func TestValidateDbSectionKPassesOnFixture(t *testing.T) {
	requirePsql(t)
	repo(t) // skip/fail like every other test when the harness is down

	out, _ := runValidator(t, "validate-db.sql", sharedConnString)
	kLines := sectionKLines(out)
	if len(kLines) == 0 {
		t.Fatalf("no Section K results in validator output:\n%s", out)
	}
	for _, line := range kLines {
		if failLine.MatchString(line) {
			t.Errorf("Section K check failed on the fixture story: %s", line)
		}
	}
}

// TestValidateDbSectionKCatchesViolations proves the invariants actually
// fire: a dedicated scratch database gets the fixture set, one auction
// invariant is broken at a time, and the named check must flip to FAIL with
// the script exiting non-zero.
func TestValidateDbSectionKCatchesViolations(t *testing.T) {
	requirePsql(t)
	if errSetupSkip != nil {
		t.Skipf("skipping: %v", errSetupSkip)
	}
	ctx := context.Background()
	db, stop, err := testdb.Start(ctx)
	if err != nil {
		t.Fatalf("starting scratch database: %v", err)
	}
	defer stop()
	if err := testfixtures.Apply(ctx, db.SQL); err != nil {
		t.Fatalf("seeding scratch database: %v", err)
	}

	requireCheckFails := func(mutate, restore, checkName string) {
		t.Helper()
		if _, err := db.SQL.ExecContext(ctx, mutate); err != nil {
			t.Fatalf("mutating fixture (%s): %v", mutate, err)
		}
		defer func() {
			if _, err := db.SQL.ExecContext(ctx, restore); err != nil {
				t.Fatalf("restoring fixture (%s): %v", restore, err)
			}
		}()
		out, ok := runValidator(t, "validate-db.sql", db.ConnString)
		if ok || !strings.Contains(out, "VALIDATION FAILED") {
			t.Errorf("validator passed despite broken invariant %q", checkName)
		}
		for _, line := range sectionKLines(out) {
			if strings.Contains(line, checkName) && failLine.MatchString(line) {
				return // the named check caught it
			}
		}
		t.Errorf("check %q did not flip to FAIL:\n%s", checkName, out)
	}

	// A batch that does not hold NFTS_PER_BATCH lots.
	requireCheckFails(
		`UPDATE cg_art_auction_batch SET num_nfts = 7 WHERE evtlog_id = 5805`,
		`UPDATE cg_art_auction_batch SET num_nfts = 8 WHERE evtlog_id = 5805`,
		"batches hold exactly 8 lots (NFTS_PER_BATCH)")

	// An outbid whose refund credit is missing.
	requireCheckFails(
		`DELETE FROM cg_art_auction_refund_credited WHERE evtlog_id = 5808`,
		`INSERT INTO cg_art_auction_refund_credited(evtlog_id, block_num, tx_id, time_stamp, contract_aid, bidder_aid, nft_id, amount)
		 VALUES (5808, 403, 1404, TO_TIMESTAMP(1767912600), 34, 23, 101, 1000000000000000)`,
		"every outbid books the exact refund credit, same transaction")

	// An anti-snipe extension that does not follow the 10-minute rule.
	requireCheckFails(
		`UPDATE cg_art_auction_bid SET end_at = TO_TIMESTAMP(1768099999) WHERE evtlog_id = 5812`,
		`UPDATE cg_art_auction_bid SET end_at = TO_TIMESTAMP(1768096500) WHERE evtlog_id = 5812`,
		"anti-snipe extensions follow the 10-minute rule (EXTENSION_DURATION)")
}

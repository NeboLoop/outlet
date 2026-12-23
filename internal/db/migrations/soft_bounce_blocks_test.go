package migrations

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// Before 0048 every Amazon SES bounce blocked the address's contacts, a
// transient one too. 0048 lifts the blocks a transient or undetermined
// bounce left, and keeps every other block: a permanent bounce, a
// complaint, a block by hand with no bounce, or one placed after the
// address's last bounce.
func TestSoftBounceBlocksLifted(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db"))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, goose.SetDialect("sqlite3"))
	goose.SetBaseFS(embedMigrations)
	require.NoError(t, goose.UpTo(conn, ".", 47))

	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key) VALUES ('o1', 'One', 'one', 'k1'), ('o2', 'Two', 'two', 'k2')`,
		`INSERT INTO contacts (id, org_id, name, email, blocked_at) VALUES
			('soft', 'o1', '', 'Soft@Example.com', '2026-12-03 18:44:13'),
			('soft-other-brand', 'o2', '', 'soft@example.com', '2026-12-03 18:44:13'),
			('undetermined', 'o1', '', 'maybe@example.com', '2026-12-03 18:44:13'),
			('soft-bounced-again', 'o1', '', 'again@example.com', '2026-12-01 09:00:00'),
			('hard', 'o1', '', 'hard@example.com', '2026-12-03 18:44:13'),
			('complained', 'o1', '', 'complained@example.com', '2026-12-03 18:44:13'),
			('by-hand', 'o1', '', 'byhand@example.com', '2026-12-03 18:44:13'),
			('by-hand-later', 'o1', '', 'later@example.com', '2026-12-10 08:00:00'),
			('not-blocked', 'o1', '', 'fine@example.com', NULL)`,
		`INSERT INTO email_bounce (id, email, email_lower, bounce_type, created_at) VALUES
			('b1', 'soft@example.com', 'soft@example.com', 'Transient', '2026-12-03 18:44:13'),
			('b2', 'maybe@example.com', 'maybe@example.com', 'Undetermined', '2026-12-03 18:44:12'),
			('b3', 'again@example.com', 'again@example.com', 'Transient', '2026-12-20 10:00:00'),
			('b4', 'hard@example.com', 'hard@example.com', 'Permanent', '2026-12-03 18:44:13'),
			('b5', 'complained@example.com', 'complained@example.com', 'Transient', '2026-12-03 18:44:13'),
			('b6', 'later@example.com', 'later@example.com', 'Transient', '2026-12-03 18:44:13'),
			('b7', 'fine@example.com', 'fine@example.com', 'Transient', '2026-12-03 18:44:13')`,
		`INSERT INTO email_complaint (id, email, email_lower) VALUES ('c1', 'complained@example.com', 'complained@example.com')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err)
	}

	require.NoError(t, goose.UpTo(conn, ".", 48))

	blocked := map[string]bool{}
	rows, err := conn.Query(`SELECT id, blocked_at IS NOT NULL FROM contacts`)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var id string
		var b bool
		require.NoError(t, rows.Scan(&id, &b))
		blocked[id] = b
	}
	require.Equal(t, map[string]bool{
		"soft": false, "soft-other-brand": false, "undetermined": false, "soft-bounced-again": false,
		"hard": true, "complained": true, "by-hand": true, "by-hand-later": true, "not-blocked": false,
	}, blocked)

	var bounces int
	require.NoError(t, conn.QueryRow(`SELECT COUNT(*) FROM email_bounce`).Scan(&bounces))
	require.Equal(t, 7, bounces, "the bounce records stay")
}

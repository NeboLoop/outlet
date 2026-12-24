package sequences

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// In the admin too, turning a sequence on for new subscribers only is one
// save: the setting, the turn-on and the exit tags are kept together or not
// at all, so a part that fails never leaves it on without its moment
// (new_since), when every contact on its list would start it.
func TestUpdateSequence_NewSubscribersOnlyTurnOnIsOneSave(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO users (id, email, password_hash, name, role, status, email_verified) VALUES ('mike', 'mike@example.com', 'x', 'M', 'agent', 'active', 1)`,
		`INSERT INTO organizations (id, name, slug, api_key, mailing_address) VALUES ('alpha-id', 'alpha', 'alpha', 'k-a', '1 Main St')`,
		`INSERT INTO org_users (org_id, user_id, role) VALUES ('alpha-id', 'mike', 'admin')`,
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES (1, 'p1', 'alpha-id', 'News', 'news')`,
		`INSERT INTO email_sequences (id, org_id, list_id, slug, name, trigger_event, sequence_type, is_active) VALUES ('remind', 'alpha-id', 1, 'remind', 'Remind', 'manual', 'lifecycle', 0)`,
		// The exit tags cannot be saved.
		`CREATE TRIGGER exit_tags_down BEFORE UPDATE OF exit_tags ON email_sequences BEGIN SELECT RAISE(ABORT, 'exit tags down'); END`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	store := db.NewStore(conn)
	user, err := access.Active(context.Background(), store, "mike")
	require.NoError(t, err)
	ctx := access.WithBrand(access.WithUser(context.Background(), user), "alpha-id")
	s := &svc.ServiceContext{DB: store}
	on, tags := true, []string{"customer"}
	update := func() (*types.SequenceInfo, error) {
		return NewUpdateSequenceLogic(ctx, s).UpdateSequence(&types.UpdateSequenceRequest{
			Id: "remind", IsActive: true, NewSubscribersOnly: &on, ExitTags: &tags,
		})
	}

	_, err = update()
	require.Error(t, err)
	var active, flag int
	var since sql.NullString
	require.NoError(t, conn.QueryRow(`SELECT is_active, new_subscribers_only, new_since FROM email_sequences WHERE id = 'remind'`).Scan(&active, &flag, &since))
	assert.Zero(t, active, "a save that failed turned the sequence on")
	assert.Zero(t, flag, "a save that failed kept new subscribers only")
	assert.False(t, since.Valid, "a save that failed stamped new_since %q", since.String)

	// Saved whole, it is on with its moment.
	_, err = conn.Exec(`DROP TRIGGER exit_tags_down`)
	require.NoError(t, err)
	got, err := update()
	require.NoError(t, err)
	assert.True(t, got.IsActive && got.NewSubscribersOnly, "%+v", got)
	assert.NotEmpty(t, got.NewSince)
	assert.Equal(t, []string{"customer"}, got.ExitTags)
}

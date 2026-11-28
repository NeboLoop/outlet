package contacts

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/middleware"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// GET /sdk/v1/contacts/:id lists the slugs of the lists the contact is
// actively subscribed to: not one they left, not one still to be confirmed.
func TestGetContact_ListsActiveSubscriptionSlugs(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db")+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key) VALUES ('org-a', 'A', 'a', 'key-a')`,
		`INSERT INTO email_lists (id, public_id, org_id, name, slug) VALUES
			(1, 'p1', 'org-a', 'News', 'news'), (2, 'p2', 'org-a', 'Beta', 'beta'),
			(3, 'p3', 'org-a', 'Old', 'old'), (4, 'p4', 'org-a', 'Waiting', 'waiting')`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('ana', 'org-a', 'Ana', 'ana@example.com'), ('bo', 'org-a', 'Bo', 'bo@example.com')`,
		`INSERT INTO list_subscribers (id, list_id, contact_id, status) VALUES
			('s1', 1, 'ana', 'active'), ('s2', 2, 'ana', 'active'),
			('s3', 3, 'ana', 'unsubscribed'), ('s4', 4, 'ana', 'pending')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err, q)
	}
	s := &svc.ServiceContext{DB: db.NewStore(conn)}
	ctx := context.WithValue(context.Background(), middleware.OrgIDKey, "org-a")

	got, err := NewGetContactLogic(ctx, s).GetContact(&types.GetContactRequest{Id: "ana"})
	require.NoError(t, err)
	assert.Equal(t, []string{"beta", "news"}, got.Lists)

	got, err = NewGetContactLogic(ctx, s).GetContact(&types.GetContactRequest{Id: "bo@example.com"})
	require.NoError(t, err)
	assert.Empty(t, got.Lists)
	assert.NotNil(t, got.Lists, "a contact on no list reads lists: [], not null")
}

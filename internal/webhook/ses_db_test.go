package webhook

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/db/migrations"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// A bounce and a complaint are recorded with an id (the queries used to
// insert NULL, and RETURNING * then failed to scan: nothing was recorded as
// handled and the contact was never blocked).
func TestProcessBounceAndComplaintRecord(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db"))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	svcCtx := &svc.ServiceContext{DB: db.NewStore(conn)}
	ctx := context.Background()

	processBounce(ctx, svcCtx, "org-1", &sesNotification{
		NotificationType: "Bounce",
		Bounce: &sesBounce{BounceType: "Permanent", BounceSubType: "General",
			BouncedRecipients: []sesBounceRecipient{{EmailAddress: "Gone@Example.com"}}},
		Mail: sesMailInfo{MessageId: "m-1", Source: "hello@mail.example.com"},
	}, []byte("{}"))
	processComplaint(ctx, svcCtx, "org-1", &sesNotification{
		NotificationType: "Complaint",
		Complaint:        &sesComplaint{ComplaintFeedbackType: "abuse", ComplainedRecipients: []sesComplaintRecipient{{EmailAddress: "angry@example.com"}}},
		Mail:             sesMailInfo{MessageId: "m-2", Source: "hello@mail.example.com"},
	}, []byte("{}"))

	var id string
	require.NoError(t, conn.QueryRow(`SELECT id FROM email_bounce WHERE email_lower = 'gone@example.com'`).Scan(&id))
	require.NotEmpty(t, id)
	require.NoError(t, conn.QueryRow(`SELECT id FROM email_complaint WHERE email_lower = 'angry@example.com'`).Scan(&id))
	require.NotEmpty(t, id)

	// A second bounce for the same address updates the row and keeps its id.
	b, err := svcCtx.DB.CreateEmailBounce(ctx, db.CreateEmailBounceParams{ID: "other", Email: "gone@example.com", EmailForLower: "gone@example.com", BounceType: "Transient"})
	require.NoError(t, err)
	require.NotEqual(t, "other", b.ID)
}

// bounceTestDB is a migrated database with two brands, each with a contact
// at the same address: a bounce is about the address, not one brand's contact.
func bounceTestDB(t *testing.T) (*sql.DB, *svc.ServiceContext) {
	t.Helper()
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "outlet.db"))
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })
	require.NoError(t, migrations.Run(conn, nil))
	for _, q := range []string{
		`INSERT INTO organizations (id, name, slug, api_key) VALUES ('org-1', 'One', 'one', 'k1'), ('org-2', 'Two', 'two', 'k2')`,
		`INSERT INTO contacts (id, org_id, name, email) VALUES ('c-1', 'org-1', 'R', 'relay@example.com'), ('c-2', 'org-2', 'R', 'Relay@Example.com')`,
	} {
		_, err := conn.Exec(q)
		require.NoError(t, err)
	}
	return conn, &svc.ServiceContext{DB: db.NewStore(conn)}
}

func bounce(ctx context.Context, svcCtx *svc.ServiceContext, bounceType, subType string) {
	processBounce(ctx, svcCtx, "org-1", &sesNotification{
		NotificationType: "Bounce",
		Bounce: &sesBounce{BounceType: bounceType, BounceSubType: subType,
			BouncedRecipients: []sesBounceRecipient{{EmailAddress: "relay@example.com"}}},
		Mail: sesMailInfo{MessageId: "m-1", Source: "hello@mail.example.com"},
	}, []byte("{}"))
}

// sendable says whether mail to a contact goes out: campaigns, sequences and
// API sends skip a blocked contact, and every send asks IsSendBlocked.
func sendable(t *testing.T, conn *sql.DB, svcCtx *svc.ServiceContext, contactID, orgID string) bool {
	t.Helper()
	var blockedAt sql.NullString
	require.NoError(t, conn.QueryRow(`SELECT blocked_at FROM contacts WHERE id = ?`, contactID).Scan(&blockedAt))
	blocked, err := svcCtx.DB.IsSendBlocked(context.Background(), db.IsSendBlockedParams{Email: "relay@example.com", OrgID: orgID, Domain: "example.com"})
	require.NoError(t, err)
	return !blockedAt.Valid && blocked == 0
}

// A transient or undetermined bounce (a full mailbox, a server refusing for
// now, Apple's relay before the sender is registered) is recorded but blocks
// no one: mail to the address keeps going out in every brand.
func TestTransientBounceLeavesContactSendable(t *testing.T) {
	for _, bounceType := range []string{"Transient", "Undetermined"} {
		t.Run(bounceType, func(t *testing.T) {
			conn, svcCtx := bounceTestDB(t)
			bounce(context.Background(), svcCtx, bounceType, "General")

			var n int
			require.NoError(t, conn.QueryRow(`SELECT COUNT(*) FROM email_bounce WHERE email_lower = 'relay@example.com'`).Scan(&n))
			require.Equal(t, 1, n, "the bounce is still recorded")
			require.True(t, sendable(t, conn, svcCtx, "c-1", "org-1"))
			require.True(t, sendable(t, conn, svcCtx, "c-2", "org-2"))
		})
	}
}

// A permanent bounce stops mail to the address in every brand.
func TestPermanentBounceBlocksContact(t *testing.T) {
	conn, svcCtx := bounceTestDB(t)
	bounce(context.Background(), svcCtx, "Permanent", "General")

	require.False(t, sendable(t, conn, svcCtx, "c-1", "org-1"))
	require.False(t, sendable(t, conn, svcCtx, "c-2", "org-2"))
}

// Unblocking a contact (the API's and the MCP tool's unblock) clears its
// address's bounce and complaint records too, so mail to it goes out again.
func TestUnblockMakesBouncedAddressSendable(t *testing.T) {
	conn, svcCtx := bounceTestDB(t)
	ctx := context.Background()
	bounce(ctx, svcCtx, "Permanent", "General")
	processComplaint(ctx, svcCtx, "org-1", &sesNotification{
		NotificationType: "Complaint",
		Complaint:        &sesComplaint{ComplaintFeedbackType: "abuse", ComplainedRecipients: []sesComplaintRecipient{{EmailAddress: "relay@example.com"}}},
		Mail:             sesMailInfo{MessageId: "m-2", Source: "hello@mail.example.com"},
	}, []byte("{}"))
	require.False(t, sendable(t, conn, svcCtx, "c-1", "org-1"))

	_, err := email.NewService(svcCtx.DB, nil).Unblock(ctx, "org-1", "relay@example.com")
	require.NoError(t, err)
	require.True(t, sendable(t, conn, svcCtx, "c-1", "org-1"))

	var n int
	require.NoError(t, conn.QueryRow(`SELECT (SELECT COUNT(*) FROM email_bounce) + (SELECT COUNT(*) FROM email_complaint)`).Scan(&n))
	require.Zero(t, n)
}

// Unblocking in one brand lifts the block there only. The other brand's
// contact at the address stays blocked, and every send from that brand
// refuses it, transactional mail too: its two checks never disagree.
func TestUnblockInOneBrandLeavesTheOtherBlocked(t *testing.T) {
	conn, svcCtx := bounceTestDB(t)
	ctx := context.Background()
	bounce(ctx, svcCtx, "Permanent", "General")

	_, err := email.NewService(svcCtx.DB, nil).Unblock(ctx, "org-1", "relay@example.com")
	require.NoError(t, err)
	require.True(t, sendable(t, conn, svcCtx, "c-1", "org-1"))

	var blockedAt sql.NullString
	require.NoError(t, conn.QueryRow(`SELECT blocked_at FROM contacts WHERE id = 'c-2'`).Scan(&blockedAt))
	require.True(t, blockedAt.Valid, "the other brand's contact stays blocked")
	blocked, err := svcCtx.DB.IsSendBlocked(ctx, db.IsSendBlockedParams{Email: "relay@example.com", OrgID: "org-2", Domain: "example.com"})
	require.NoError(t, err)
	require.EqualValues(t, 1, blocked, "the other brand's sends refuse its blocked contact")
}

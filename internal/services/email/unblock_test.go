package email

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/services/crypto"
)

// sesCalls answers Amazon SES's API and keeps the calls made to it.
func sesCalls(t *testing.T) *[]string {
	t.Helper()
	var mu sync.Mutex
	calls := &[]string{}
	ses := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		*calls = append(*calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(ses.Close)
	t.Setenv("AWS_ENDPOINT_URL", ses.URL)
	// Nothing from this machine's own AWS setup
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", t.TempDir()+"/none")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/none")
	return calls
}

func sendBlocked(t *testing.T, store *db.Store, orgID, address string) bool {
	t.Helper()
	blocked, err := store.IsSendBlocked(context.Background(), db.IsSendBlockedParams{Email: address, OrgID: orgID, Domain: address[strings.Index(address, "@")+1:]})
	if err != nil {
		t.Fatal(err)
	}
	return blocked == 1
}

func contactBlocked(t *testing.T, store *db.Store, id string) bool {
	t.Helper()
	var blockedAt sql.NullString
	if err := store.GetDB().QueryRow(`SELECT blocked_at FROM contacts WHERE id = ?`, id).Scan(&blockedAt); err != nil {
		t.Fatal(err)
	}
	return blockedAt.Valid
}

// Unblocking an address in a brand sends to it again from that brand: its
// contact's block, the address's bounce and complaint records, and the
// suppression list entry of the Amazon SES account the brand sends through
// (where SES would drop the mail and report a permanent bounce that blocks
// the address again) all go. The other brand's contact stays blocked.
func TestUnblock(t *testing.T) {
	calls := sesCalls(t)
	_, store := newTestService(t)
	cs, err := crypto.NewService(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	s := NewService(store, cs)
	ctx := context.Background()
	if _, err := s.CreatePathway(ctx, "org-a", PathwayInput{Provider: ProviderSES, Name: "SES", AWSAccessKey: "AKIA1", AWSSecretKey: "secret"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetDB().Exec(`INSERT INTO contacts (id, org_id, name, email) VALUES ('c-a', 'org-a', 'R', 'r@x.example'), ('c-b', 'org-b', 'R', 'R@X.example')`); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordBounce(ctx, db.CreateEmailBounceParams{ID: "b", Email: "r@x.example", EmailForLower: "r@x.example", BounceType: "Permanent"}); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordComplaint(ctx, db.CreateEmailComplaintParams{ID: "c", Email: "r@x.example", EmailForLower: "r@x.example"}); err != nil {
		t.Fatal(err)
	}
	if !contactBlocked(t, store, "c-a") || !contactBlocked(t, store, "c-b") || !sendBlocked(t, store, "org-a", "r@x.example") {
		t.Fatal("a permanent bounce blocks the address in every brand")
	}

	failed, err := s.Unblock(ctx, "org-a", "R@x.example")
	if err != nil {
		t.Fatal(err)
	}
	if len(failed) != 0 {
		t.Errorf("SES failures: %+v", failed)
	}
	if contactBlocked(t, store, "c-a") || sendBlocked(t, store, "org-a", "r@x.example") {
		t.Error("unblocked in org-a, mail to the address still refused there")
	}
	var records int
	if err := store.GetDB().QueryRow(`SELECT (SELECT COUNT(*) FROM email_bounce) + (SELECT COUNT(*) FROM email_complaint)`).Scan(&records); err != nil {
		t.Fatal(err)
	}
	if records != 0 {
		t.Errorf("%d bounce and complaint records left", records)
	}
	if len(*calls) != 1 || (*calls)[0] != "DELETE /v2/email/suppression/addresses/r@x.example" {
		t.Errorf("SES calls: %v", *calls)
	}
	if !contactBlocked(t, store, "c-b") || !sendBlocked(t, store, "org-b", "r@x.example") {
		t.Error("org-b's contact stays blocked until it is unblocked there")
	}
}

// An address that never became a contact (transactional mail only) is
// unblocked by its address all the same.
func TestUnblockAnAddressWithNoContact(t *testing.T) {
	sesCalls(t)
	s, store := newTestService(t)
	ctx := context.Background()
	if err := store.RecordBounce(ctx, db.CreateEmailBounceParams{ID: "b", Email: "api@x.example", EmailForLower: "api@x.example", BounceType: "Permanent"}); err != nil {
		t.Fatal(err)
	}
	if !sendBlocked(t, store, "org-a", "api@x.example") {
		t.Fatal("a permanent bounce stops mail")
	}
	if _, err := s.Unblock(ctx, "org-a", "api@x.example"); err != nil {
		t.Fatal(err)
	}
	if sendBlocked(t, store, "org-a", "api@x.example") {
		t.Error("unblocked, mail to the address still refused")
	}
}

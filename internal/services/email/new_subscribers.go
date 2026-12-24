package email

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/outlet-sh/outlet/internal/db"
)

// A sequence can be for new subscribers only: it starts for a contact only
// when their subscription to its list began after the second of new_since,
// the moment it was turned on with the setting (both are kept to the
// second, so one that began in that same second is not counted as new).
// Who was on the list before then never starts it, by a rule or by hand,
// whatever they do later. The moment is stamped when the sequence is turned
// on (UpdateSequence) or when the setting is set on a sequence that is on,
// kept while it is turned off and on again, and cleared with the setting.
// A subscription's start is its subscribed_at: now, or the moment a caller
// gives (the SDK subscribe's subscribed_at, when the person signed up with
// the caller), which also moves an existing subscription's start earlier,
// never later.

// ErrNewSubscribersNeedList means new subscribers only was set on a sequence
// that has no list to join: one on no list, or an outreach sequence, which
// mails prospects.
var ErrNewSubscribersNeedList = errors.New("new subscribers only is for a sequence on a list, not an outreach sequence: it starts only for people who joined its list after it was turned on")

// JoinedBefore is StartRefusal's reason for a contact whose subscription to
// the list of a sequence for new subscribers only began before it was
// turned on.
const JoinedBefore = "the contact joined the sequence's list before it was turned on for new subscribers only"

// CheckNewSubscribersOnly says why a sequence of sequenceType on listID can't
// be set to new subscribers only (on), nil when it can or on is false.
// Checked before a sequence is saved, so a refusal changes nothing.
func CheckNewSubscribersOnly(sequenceType string, listID sql.NullInt64, on bool) error {
	if on && (sequenceType == "outreach" || !listID.Valid) {
		return ErrNewSubscribersNeedList
	}
	return nil
}

// SaveSequence saves an update of a sequence in one transaction: its fields
// (UpdateSequence) and, when given (not nil), its exit tags and its new
// subscribers only, which reads the type and list just saved. A sequence
// turned on with new subscribers only in the same save is stamped
// (new_since) in that transaction, so no start ever sees it on without its
// moment, and a save that fails changes nothing. It returns the exit tags
// as saved (nil when not given).
func SaveSequence(ctx context.Context, store *db.Store, update db.UpdateSequenceParams, newSubscribersOnly *bool, exitTags *[]string) ([]string, error) {
	var saved []string
	err := store.ExecTx(ctx, func(q *db.Queries) error {
		if err := q.UpdateSequence(ctx, update); err != nil {
			return fmt.Errorf("save sequence: %w", err)
		}
		if exitTags != nil {
			var err error
			if saved, err = SetExitTags(ctx, q, update.ID, *exitTags); err != nil {
				return err
			}
		}
		if newSubscribersOnly != nil {
			if _, err := SetNewSubscribersOnly(ctx, q, update.ID, *newSubscribersOnly); err != nil {
				return err
			}
		}
		return nil
	})
	return saved, err
}

// SetNewSubscribersOnly sets or clears a sequence's new subscribers only, and
// returns its new_since as kept: the moment it was turned on with it, "" while
// it has not been (or once cleared). q is the store or a transaction's
// queries (SaveSequence).
func SetNewSubscribersOnly(ctx context.Context, q db.Querier, sequenceID string, on bool) (string, error) {
	seq, err := q.GetSequenceByID(ctx, sequenceID)
	if err != nil {
		return "", fmt.Errorf("sequence %s: %w", sequenceID, err)
	}
	if err := CheckNewSubscribersOnly(seq.SequenceType.String, seq.ListID, on); err != nil {
		return "", err
	}
	flag := int64(0)
	if on {
		flag = 1
	}
	since, err := q.SetSequenceNewSubscribersOnly(ctx, db.SetSequenceNewSubscribersOnlyParams{ID: sequenceID, NewSubscribersOnly: flag})
	if err != nil {
		return "", fmt.Errorf("save new subscribers only: %w", err)
	}
	return since.String, nil
}

// joinedSince reports whether a subscription that began at subscribedAt (as
// the database keeps it: SQLite's datetime() in UTC, or RFC 3339) began
// after since. Both are kept to the second, so a start in the same second
// as since may have come before it: it is not one since. Nor is a start
// that cannot be read.
func joinedSince(subscribedAt, since string) bool {
	at, ok := dbTime(subscribedAt)
	from, ok2 := dbTime(since)
	return ok && ok2 && at.After(from)
}

func dbTime(s string) (time.Time, bool) {
	for _, layout := range []string{TimeLayout, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

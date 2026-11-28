package email

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/outlet-sh/outlet/internal/db"

	"github.com/zeromicro/go-zero/core/logx"
)

// A sequence can name exit tags: when one is added to a contact, their run of
// the sequence stops, with the tag as its stopped reason, and what it still
// had waiting is cancelled. A contact who already has one is not started.

// CleanTags is tags as a sequence keeps them: trimmed, without empty ones or
// repeats, in their order.
func CleanTags(tags []string) []string {
	out := []string{}
	for _, t := range tags {
		if t = strings.TrimSpace(t); t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

// ExitTags reads a sequence's stored exit tags.
func ExitTags(stored string) []string {
	var tags []string
	if err := json.Unmarshal([]byte(stored), &tags); err != nil {
		return []string{}
	}
	return CleanTags(tags)
}

// SetExitTags saves the tags that end a contact's run of the sequence, and
// returns them as kept.
func SetExitTags(ctx context.Context, store *db.Store, sequenceID string, tags []string) ([]string, error) {
	tags = CleanTags(tags)
	raw, err := json.Marshal(tags)
	if err != nil {
		return nil, err
	}
	if err := store.SetSequenceExitTags(ctx, db.SetSequenceExitTagsParams{ID: sequenceID, ExitTags: string(raw)}); err != nil {
		return nil, fmt.Errorf("save exit tags: %w", err)
	}
	return tags, nil
}

// ExitReason is a sequence's stopped reason when tag ended it.
func ExitReason(tag string) string { return "tag: " + tag }

// HeldExitTag is the exit tag of a sequence (its stored exit_tags) the
// contact already has, or "": a contact who has one is not started on it.
func HeldExitTag(ctx context.Context, store *db.Store, contactID, exitTags string) string {
	for _, tag := range ExitTags(exitTags) {
		if hasTag(ctx, store, contactID, tag) {
			return tag
		}
	}
	return ""
}

func hasTag(ctx context.Context, store *db.Store, contactID, tag string) bool {
	has, err := store.HasContactTag(ctx, db.HasContactTagParams{ContactID: sql.NullString{String: contactID, Valid: true}, Tag: tag})
	return err == nil && has == 1
}

// exitOnTag ends the contact's open runs of every sequence that names tag
// among its exit tags, and cancels what they still had waiting.
func (s *SequenceService) exitOnTag(ctx context.Context, contactID, tag string) {
	states, err := s.db.ListOpenSequenceStatesForContact(ctx, sql.NullString{String: contactID, Valid: true})
	if err != nil {
		logx.Errorf("Exit tags for tag %q on contact %s: %v", tag, contactID, err)
		return
	}
	for _, st := range states {
		if !slices.Contains(ExitTags(st.ExitTags), tag) {
			continue
		}
		if err := s.db.StopSequenceState(ctx, db.StopSequenceStateParams{StoppedReason: ExitReason(tag), ID: st.ID}); err != nil {
			logx.Errorf("Stop sequence %s for contact %s on tag %q: %v", st.Slug, contactID, tag, err)
			continue
		}
		if err := s.db.CancelPendingEmailsForContactSequence(ctx, db.CancelPendingEmailsForContactSequenceParams{
			ContactID: sql.NullString{String: contactID, Valid: true}, SequenceID: st.SequenceID,
		}); err != nil {
			logx.Errorf("Cancel the waiting emails of sequence %s for contact %s: %v", st.Slug, contactID, err)
		}
		logx.Infof("Contact %s left sequence %s: tag %q", contactID, st.Slug, tag)
	}
}

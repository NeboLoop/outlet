package db

import (
	"context"
	"database/sql"
)

// RecordBounce records a bounce for an address. A permanent one (as stored:
// a later transient bounce never softens it) blocks the address's contacts
// in every brand, and the send gate refuses the address (IsSendBlocked). A
// transient or undetermined one (a full mailbox, a server refusing for now,
// Apple's relay before the sender is registered) says nothing lasting about
// the address: it is recorded and blocks no one. Amazon SES's notifications
// and outreach mailboxes' delivery reports both record bounces here.
func (s *Store) RecordBounce(ctx context.Context, arg CreateEmailBounceParams) error {
	return s.ExecTx(ctx, func(q *Queries) error {
		b, err := q.CreateEmailBounce(ctx, arg)
		if err != nil || b.BounceType != "Permanent" {
			return err
		}
		return q.BlockContactByEmail(ctx, arg.Email)
	})
}

// RecordComplaint records a complaint about an address's mail and blocks
// the address's contacts in every brand; the send gate refuses the address.
// Amazon SES's notifications and outreach replies both record complaints here.
func (s *Store) RecordComplaint(ctx context.Context, arg CreateEmailComplaintParams) error {
	return s.ExecTx(ctx, func(q *Queries) error {
		if _, err := q.CreateEmailComplaint(ctx, arg); err != nil {
			return err
		}
		return q.BlockContactByEmail(ctx, arg.Email)
	})
}

// Unblock lifts what stops a brand's mail to an address in Outlet's own
// records: the block on the brand's contact at the address, if it has one,
// and the address's bounce and complaint records, which stop mail to it from
// every brand. Other brands' contacts at the address stay blocked until each
// is unblocked there; the brand's suppressed emails and blocked domains stay,
// lifted on the blocklist. email.Service.Unblock is the one unblock.
func (s *Store) Unblock(ctx context.Context, orgID, address string) error {
	return s.ExecTx(ctx, func(q *Queries) error {
		if err := q.UnblockContactByEmail(ctx, UnblockContactByEmailParams{OrgID: sql.NullString{String: orgID, Valid: true}, Email: address}); err != nil {
			return err
		}
		if err := q.DeleteEmailBounce(ctx, address); err != nil {
			return err
		}
		return q.DeleteEmailComplaint(ctx, address)
	})
}

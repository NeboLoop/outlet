package db

import "context"

// UnblockContact unblocks a contact so mail to it goes out again: it clears
// the contact's block and its address's bounce and complaint records, which
// stop mail to the address from every brand (IsSendBlocked). The brand's
// suppressed emails and blocked domains stay as they are; they are lifted on
// the blocklist.
func (s *Store) UnblockContact(ctx context.Context, id string) error {
	return s.ExecTx(ctx, func(q *Queries) error {
		c, err := q.GetContactByID(ctx, id)
		if err != nil {
			return err
		}
		if err := q.UnblockContact(ctx, id); err != nil {
			return err
		}
		if err := q.DeleteEmailBounce(ctx, c.Email); err != nil {
			return err
		}
		return q.DeleteEmailComplaint(ctx, c.Email)
	})
}

-- +goose Up
-- Until now every bounce Amazon SES reported blocked the address's contacts
-- in every brand, a transient one too (a full mailbox, a server refusing for
-- now, Apple's private relay before the sender was registered). Only a
-- permanent bounce blocks now (Store.RecordBounce). This lifts the blocks a
-- transient or undetermined bounce left: a contact blocked no later than its
-- address's last bounce, when the address has no permanent bounce and no
-- complaint. A block placed by hand after the last bounce, or on an address
-- that never bounced, stays.
UPDATE contacts SET blocked_at = NULL, updated_at = datetime('now')
WHERE blocked_at IS NOT NULL
  AND EXISTS (SELECT 1 FROM email_bounce b
              WHERE b.email_lower = LOWER(contacts.email) AND b.bounce_type <> 'Permanent'
                AND contacts.blocked_at <= datetime(b.created_at, '+1 minute'))
  AND NOT EXISTS (SELECT 1 FROM email_complaint c WHERE c.email_lower = LOWER(contacts.email));

-- +goose Down
-- The blocks lifted are not put back: they were never meant to be.
SELECT 1;

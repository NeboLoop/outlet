-- +goose Up
-- A sequence for new subscribers only (new_subscribers_only = 1) starts for a
-- contact only when their subscription to its list began at or after
-- new_since: the moment it was turned on with the setting, stamped then and
-- kept while it is turned off and on again, cleared with the setting. Who
-- was on the list before that moment never starts it, whatever they do.
ALTER TABLE email_sequences ADD COLUMN new_subscribers_only INTEGER NOT NULL DEFAULT 0;
ALTER TABLE email_sequences ADD COLUMN new_since TEXT;

-- +goose Down
ALTER TABLE email_sequences DROP COLUMN new_since;
ALTER TABLE email_sequences DROP COLUMN new_subscribers_only;

-- +goose Up
-- The tags that end a contact's run of a sequence (a JSON array, such as
-- ["customer"]): when one is added to the contact, their state in it stops
-- with the tag as the reason and what it still had waiting is cancelled.
ALTER TABLE email_sequences ADD COLUMN exit_tags TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE email_sequences DROP COLUMN exit_tags;

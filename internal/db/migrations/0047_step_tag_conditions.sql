-- +goose Up
-- A step's tag condition, checked when its time comes: it is sent only to a
-- contact who has send_if_tag (when set) and not to one who has
-- send_unless_tag (when set). A step whose condition fails is skipped, the
-- skip recorded on its queued email, and the next step's delay counts from
-- the skip.
ALTER TABLE email_templates ADD COLUMN send_if_tag TEXT NOT NULL DEFAULT '';
ALTER TABLE email_templates ADD COLUMN send_unless_tag TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE email_templates DROP COLUMN send_unless_tag;
ALTER TABLE email_templates DROP COLUMN send_if_tag;

-- +goose Up
-- A contact's language (a BCP 47 tag such as es or pt-BR; '' when unknown)
-- picks the translation of each email they get. An enrollment's variables
-- (a JSON object) fill merge tags in the emails of that sequence.
ALTER TABLE contacts ADD COLUMN language TEXT NOT NULL DEFAULT '';
ALTER TABLE contact_sequence_state ADD COLUMN variables TEXT NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE contact_sequence_state DROP COLUMN variables;
ALTER TABLE contacts DROP COLUMN language;

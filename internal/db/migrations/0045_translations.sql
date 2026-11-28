-- +goose Up
-- Translations of a sequence step and of a transactional email, one per
-- language (a BCP 47 tag). The step or email itself is the master: a contact
-- gets the translation for their language (pt-BR, else pt), else the master.
-- source_version is the master's version (a hash of its subject, HTML and
-- text) the translation was made from: when the master changes, reads show
-- the translation as out of date, and it still sends until it is replaced.
CREATE TABLE IF NOT EXISTS email_template_translations (
    template_id TEXT NOT NULL REFERENCES email_templates(id) ON DELETE CASCADE,
    language TEXT NOT NULL,
    subject TEXT NOT NULL,
    html_body TEXT NOT NULL DEFAULT '',
    plain_text TEXT NOT NULL DEFAULT '',
    source_version TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (template_id, language)
);

CREATE TABLE IF NOT EXISTS transactional_email_translations (
    template_id TEXT NOT NULL REFERENCES transactional_emails(id) ON DELETE CASCADE,
    language TEXT NOT NULL,
    subject TEXT NOT NULL,
    html_body TEXT NOT NULL DEFAULT '',
    plain_text TEXT NOT NULL DEFAULT '',
    source_version TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (template_id, language)
);

-- +goose Down
DROP TABLE IF EXISTS transactional_email_translations;
DROP TABLE IF EXISTS email_template_translations;

-- Translations of sequence steps (email_template_translations) and of
-- transactional emails (transactional_email_translations). email.SetTranslation
-- and the other translation functions are the one way to use them.

-- name: UpsertStepTranslation :one
INSERT INTO email_template_translations (template_id, language, subject, html_body, plain_text, source_version)
VALUES (sqlc.arg(template_id), sqlc.arg(language), sqlc.arg(subject), sqlc.arg(html_body), sqlc.arg(plain_text), sqlc.arg(source_version))
ON CONFLICT(template_id, language) DO UPDATE SET
    subject = excluded.subject, html_body = excluded.html_body, plain_text = excluded.plain_text,
    source_version = excluded.source_version, updated_at = datetime('now')
RETURNING *;

-- name: ListStepTranslations :many
SELECT * FROM email_template_translations WHERE template_id = sqlc.arg(template_id) ORDER BY language;

-- name: DeleteStepTranslation :execrows
DELETE FROM email_template_translations WHERE template_id = sqlc.arg(template_id) AND language = sqlc.arg(language);

-- name: UpsertTransactionalTranslation :one
INSERT INTO transactional_email_translations (template_id, language, subject, html_body, plain_text, source_version)
VALUES (sqlc.arg(template_id), sqlc.arg(language), sqlc.arg(subject), sqlc.arg(html_body), sqlc.arg(plain_text), sqlc.arg(source_version))
ON CONFLICT(template_id, language) DO UPDATE SET
    subject = excluded.subject, html_body = excluded.html_body, plain_text = excluded.plain_text,
    source_version = excluded.source_version, updated_at = datetime('now')
RETURNING *;

-- name: ListTransactionalTranslations :many
SELECT * FROM transactional_email_translations WHERE template_id = sqlc.arg(template_id) ORDER BY language;

-- name: DeleteTransactionalTranslation :execrows
DELETE FROM transactional_email_translations WHERE template_id = sqlc.arg(template_id) AND language = sqlc.arg(language);

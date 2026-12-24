-- name: GetEmailListByOrgAndSlug :one
SELECT * FROM email_lists
WHERE org_id = sqlc.arg(org_id) AND slug = sqlc.arg(slug)
LIMIT 1;

-- name: CreateEmailList :one
INSERT INTO email_lists (
    public_id, org_id, name, slug, description, double_optin, created_at, updated_at
) VALUES (
    sqlc.arg(public_id), sqlc.arg(org_id), sqlc.arg(name), sqlc.arg(slug), sqlc.arg(description),
    sqlc.arg(double_optin), datetime('now'), datetime('now')
) RETURNING *;

-- name: ListEmailLists :many
-- A brand's lists of one kind: subscribers (newsletter lists) or outreach
-- (empty: every list).
SELECT * FROM email_lists
WHERE org_id = sqlc.arg(org_id)
  AND (CAST(sqlc.arg(kind) AS TEXT) = '' OR kind = sqlc.arg(kind))
ORDER BY created_at DESC;

-- name: GetAllOrgsListCounts :many
SELECT
    org_id,
    COUNT(*) as list_count
FROM email_lists
GROUP BY org_id;

-- name: GetEmailList :one
SELECT * FROM email_lists
WHERE id = sqlc.arg(id);

-- name: GetEmailListByPublicID :one
SELECT * FROM email_lists
WHERE public_id = sqlc.arg(public_id);

-- name: UpdateEmailList :one
UPDATE email_lists
SET name = COALESCE(sqlc.arg(name), name),
    description = COALESCE(sqlc.arg(description), description),
    double_optin = COALESCE(sqlc.arg(double_optin), double_optin),
    confirmation_email_subject = COALESCE(NULLIF(sqlc.arg(confirmation_subject), ''), confirmation_email_subject),
    confirmation_email_body = COALESCE(NULLIF(sqlc.arg(confirmation_body), ''), confirmation_email_body),
    thank_you_url = COALESCE(NULLIF(sqlc.arg(thank_you_url), ''), thank_you_url),
    confirm_redirect_url = COALESCE(NULLIF(sqlc.arg(confirm_redirect_url), ''), confirm_redirect_url),
    already_subscribed_url = COALESCE(NULLIF(sqlc.arg(already_subscribed_url), ''), already_subscribed_url),
    unsubscribe_redirect_url = COALESCE(NULLIF(sqlc.arg(unsubscribe_redirect_url), ''), unsubscribe_redirect_url),
    thank_you_email_enabled = COALESCE(sqlc.arg(thank_you_email_enabled), thank_you_email_enabled),
    thank_you_email_subject = COALESCE(NULLIF(sqlc.arg(thank_you_email_subject), ''), thank_you_email_subject),
    thank_you_email_body = COALESCE(NULLIF(sqlc.arg(thank_you_email_body), ''), thank_you_email_body),
    goodbye_email_enabled = COALESCE(sqlc.arg(goodbye_email_enabled), goodbye_email_enabled),
    goodbye_email_subject = COALESCE(NULLIF(sqlc.arg(goodbye_email_subject), ''), goodbye_email_subject),
    goodbye_email_body = COALESCE(NULLIF(sqlc.arg(goodbye_email_body), ''), goodbye_email_body),
    unsubscribe_behavior = COALESCE(NULLIF(sqlc.arg(unsubscribe_behavior), ''), unsubscribe_behavior),
    unsubscribe_scope = COALESCE(NULLIF(sqlc.arg(unsubscribe_scope), ''), unsubscribe_scope),
    updated_at = datetime('now')
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteEmailList :exec
DELETE FROM email_lists
WHERE id = sqlc.arg(id);

-- name: SubscribeToList :one
-- Never reactivates an unsubscribed subscriber: that one stays unsubscribed
-- (status 'unsubscribed' comes back). Only a fresh double opt-in
-- confirmation (SubscribeToListPending, then ConfirmListSubscription)
-- subscribes them again. A new subscription starts at subscribed_at when
-- given (when the person signed up with the caller), else now; an existing
-- one keeps its own (MoveSubscriptionStartEarlier moves it back).
INSERT INTO list_subscribers (
    id, list_id, contact_id, status, subscribed_at
) VALUES (
    sqlc.arg(id), sqlc.arg(list_id), sqlc.arg(contact_id), 'active', COALESCE(CAST(sqlc.narg(subscribed_at) AS TEXT), datetime('now'))
)
ON CONFLICT (list_id, contact_id) DO UPDATE
SET status = CASE WHEN list_subscribers.status = 'unsubscribed' THEN 'unsubscribed' ELSE 'active' END,
    unsubscribed_at = CASE WHEN list_subscribers.status = 'unsubscribed' THEN list_subscribers.unsubscribed_at ELSE NULL END
RETURNING *;

-- name: MoveSubscriptionStartEarlier :exec
-- A subscription starts no later than when the person signed up with the
-- caller (the SDK subscribe's subscribed_at): one made later by any other
-- way in (an admin add, an import, the public page, list.subscribe), which
-- starts at its own moment, moves back to it, so a sequence for new
-- subscribers only never counts a person who signed up before it was
-- turned on. Never moves a start later.
UPDATE list_subscribers SET subscribed_at = CAST(sqlc.arg(subscribed_at) AS TEXT)
WHERE list_id = sqlc.arg(list_id) AND contact_id = sqlc.arg(contact_id)
  AND (subscribed_at IS NULL OR julianday(CAST(sqlc.arg(subscribed_at) AS TEXT)) < julianday(subscribed_at));

-- name: UnsubscribeFromList :exec
UPDATE list_subscribers
SET status = 'unsubscribed', unsubscribed_at = datetime('now')
WHERE list_id = sqlc.arg(list_id) AND contact_id = sqlc.arg(contact_id);

-- name: GetListSubscriber :one
SELECT * FROM list_subscribers
WHERE list_id = sqlc.arg(list_id) AND contact_id = sqlc.arg(contact_id);

-- name: ListContactSubscriptions :many
-- Every list subscription of a contact, whatever its status.
SELECT id, list_id FROM list_subscribers WHERE contact_id = sqlc.arg(contact_id);

-- name: ListContactActiveListSlugs :many
-- The slugs of the lists a contact is actively subscribed to: not
-- unsubscribed, not waiting on a confirmation.
SELECT el.slug FROM list_subscribers ls
JOIN email_lists el ON el.id = ls.list_id
WHERE ls.contact_id = sqlc.arg(contact_id) AND ls.status = 'active'
ORDER BY el.slug;

-- name: ListListSubscribers :many
SELECT ls.*, c.email, c.name, c.validation_status, c.validation_sub_status, c.language
FROM list_subscribers ls
JOIN contacts c ON c.id = ls.contact_id
WHERE ls.list_id = sqlc.arg(list_id)
  AND (sqlc.arg(filter_status) IS NULL OR sqlc.arg(filter_status) = '' OR ls.status = sqlc.arg(filter_status))
ORDER BY ls.subscribed_at DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountListSubscribers :one
SELECT COUNT(*) as count FROM list_subscribers
WHERE list_id = sqlc.arg(list_id)
  AND (sqlc.arg(filter_status) IS NULL OR sqlc.arg(filter_status) = '' OR status = sqlc.arg(filter_status));

-- name: SubscribeToListPending :one
-- A new subscription starts at subscribed_at when given, else now (as
-- SubscribeToList); an existing one keeps its own.
INSERT INTO list_subscribers (
    id, list_id, contact_id, status, verification_token, verification_sent_at, subscribed_at
) VALUES (
    sqlc.arg(id), sqlc.arg(list_id), sqlc.arg(contact_id), 'pending',
    sqlc.arg(verification_token), datetime('now'), COALESCE(CAST(sqlc.narg(subscribed_at) AS TEXT), datetime('now'))
)
ON CONFLICT (list_id, contact_id) DO UPDATE
SET status = CASE
    WHEN list_subscribers.status = 'active' THEN 'active'
    ELSE 'pending'
END,
verification_token = CASE
    WHEN list_subscribers.status = 'active' THEN list_subscribers.verification_token
    ELSE EXCLUDED.verification_token
END,
verification_sent_at = CASE
    WHEN list_subscribers.status = 'active' THEN list_subscribers.verification_sent_at
    ELSE datetime('now')
END,
unsubscribed_at = NULL
RETURNING *;

-- name: ConfirmListSubscription :one
UPDATE list_subscribers
-- The token is kept so opening the link again (a link scanner often opens
-- it first) shows "confirmed" instead of "invalid link"
SET status = 'active', verified_at = datetime('now')
WHERE verification_token = sqlc.arg(token) AND status = 'pending'
RETURNING *;

-- name: GetListSubscriberByToken :one
SELECT ls.*, el.name as list_name, el.org_id
FROM list_subscribers ls
JOIN email_lists el ON el.id = ls.list_id
WHERE ls.verification_token = sqlc.arg(token);

-- name: RemoveSubscriberFromList :exec
DELETE FROM list_subscribers
WHERE list_id = sqlc.arg(list_id) AND contact_id = sqlc.arg(contact_id);

-- name: GetListSubscriberByID :one
SELECT ls.*, c.email, c.name
FROM list_subscribers ls
JOIN contacts c ON c.id = ls.contact_id
WHERE ls.id = sqlc.arg(id);

-- name: CountActiveSubscribers :one
SELECT COUNT(*) as count FROM list_subscribers
WHERE list_id = sqlc.arg(list_id) AND status = 'active';

-- name: CheckListSubscription :one
SELECT COUNT(*) as count FROM list_subscribers
WHERE list_id = sqlc.arg(list_id) AND contact_id = sqlc.arg(contact_id);

-- name: CreateListSubscriber :one
INSERT INTO list_subscribers (id, list_id, contact_id, status, subscribed_at)
VALUES (sqlc.arg(id), sqlc.arg(list_id), sqlc.arg(contact_id), sqlc.arg(status), datetime('now'))
ON CONFLICT (list_id, contact_id) DO NOTHING
RETURNING *;

-- name: GetListSubscriberDetail :one
SELECT
    ls.id,
    ls.list_id,
    ls.contact_id,
    ls.status,
    ls.subscribed_at,
    ls.verified_at,
    ls.unsubscribed_at,
    c.email,
    c.name,
    c.source,
    c.created_at as contact_created_at,
    c.email_verified,
    c.gdpr_consent,
    c.gdpr_consent_at,
    c.blocked_at,
    c.language,
    -- Email stats: count from campaign_sends for this contact
    COALESCE((SELECT COUNT(*) FROM campaign_sends cs WHERE cs.contact_id = c.id), 0) as emails_sent,
    COALESCE((SELECT COUNT(*) FROM campaign_sends cs WHERE cs.contact_id = c.id AND cs.opened_at IS NOT NULL), 0) as emails_opened,
    COALESCE((SELECT COUNT(*) FROM campaign_sends cs WHERE cs.contact_id = c.id AND cs.clicked_at IS NOT NULL), 0) as emails_clicked,
    -- Last activity timestamps
    (SELECT MAX(sent_at) FROM campaign_sends cs WHERE cs.contact_id = c.id) as last_email_at,
    (SELECT MAX(opened_at) FROM campaign_sends cs WHERE cs.contact_id = c.id AND opened_at IS NOT NULL) as last_open_at,
    (SELECT MAX(clicked_at) FROM campaign_sends cs WHERE cs.contact_id = c.id AND clicked_at IS NOT NULL) as last_click_at
FROM list_subscribers ls
JOIN contacts c ON c.id = ls.contact_id
WHERE ls.id = sqlc.arg(id);

-- name: GetSubscriberCampaignActivity :many
SELECT
    cs.id,
    cs.campaign_id,
    ec.name as campaign_name,
    ec.subject as campaign_subject,
    cs.status,
    cs.sent_at,
    cs.opened_at,
    cs.open_count,
    cs.clicked_at,
    cs.click_count
FROM campaign_sends cs
LEFT JOIN email_campaigns ec ON ec.id = cs.campaign_id
WHERE cs.contact_id = sqlc.arg(contact_id)
ORDER BY cs.sent_at DESC
LIMIT 50;

-- name: GetSubscriberSequenceEnrollments :many
SELECT
    css.id,
    css.sequence_id,
    es.name as sequence_name,
    css.current_position,
    css.is_active,
    css.started_at,
    css.completed_at,
    css.paused_at,
    css.unsubscribed_at
FROM contact_sequence_state css
LEFT JOIN email_sequences es ON es.id = css.sequence_id
WHERE css.contact_id = sqlc.arg(contact_id)
ORDER BY css.started_at DESC;

-- name: ListListSubscribersForExport :many
-- One page of a list's export, in the order subscribers joined the list,
-- after the subscriber that ended the page before (empty keys to start).
SELECT ls.id, ls.status, ls.subscribed_at, ls.verified_at, ls.unsubscribed_at,
       c.email, c.name, c.created_at AS contact_created_at
FROM list_subscribers ls
JOIN contacts c ON c.id = ls.contact_id
WHERE ls.list_id = sqlc.arg(list_id)
  AND COALESCE(ls.subscribed_at, '') >= CAST(sqlc.arg(after_subscribed_at) AS TEXT) -- lets the index seek
  AND (COALESCE(ls.subscribed_at, ''), ls.id) > (CAST(sqlc.arg(after_subscribed_at) AS TEXT), CAST(sqlc.arg(after_id) AS TEXT))
  AND (sqlc.arg(filter_status) = '' OR ls.status = sqlc.arg(filter_status))
ORDER BY COALESCE(ls.subscribed_at, ''), ls.id
LIMIT sqlc.arg(limit_count);

-- name: ListCustomFieldValuesForSubscribers :many
SELECT subscriber_id, field_id, value FROM custom_field_values
WHERE subscriber_id IN (sqlc.slice(subscriber_ids));

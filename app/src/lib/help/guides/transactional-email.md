# Transactional email from your app

Transactional email is mail one person needs because of something they did: a receipt, a sign-in link, a password reset. Your app, website or online store asks Outlet to send it, through Outlet's API or over SMTP. This guide covers templates, the API, SMTP and the brand's API key.

Transactional mail goes out through the pathway that carries **Transactional** in **Settings**, **Sending**. Keep it apart from marketing so a newsletter problem never delays a receipt. See [How sending works](/help/how-sending-works).

## Your brand's API key

Every request from your app carries the brand's API key.

1. Open the brand's **Settings**, **General**.
2. Under **API Key**, press the copy button.
3. Give it to whoever builds your app. Treat it like a password.

**Regenerate Key** makes a new key. The old one stops working at once, so update your apps the same day.

This key is only for sending and subscribing. AI assistants use MCP keys instead; see [Connect an AI assistant over MCP, and API keys](/help/mcp-and-api-keys).

## Create a template

Templates let you change an email's wording without touching your app.

1. Open **Transactional** and press **New Template**.
2. **Name**: for your own reference.
3. **Slug**: the short name your app uses to pick this email, such as `password-reset`.
4. **Subject**: it can hold variables, such as `Reset your password, {{name}}`.
5. Press **Create and edit**.
6. Write the **HTML body**, and the **Plain-text version** (shown by mail apps that don't display HTML; it helps delivery).
7. Use `{{variable}}` wherever your app supplies a value, such as `{{reset_link}}`. Fill in **Sample values** to see them in the **Preview**.
8. Press **Save changes**.
9. Under **Send a test**, press **Send test**. It sends the saved version.

Empty sender fields use the brand's settings. A template switched off shows "Inactive: sends are refused".

## Send through the API

Your developer sends a `POST` to `https://your-outlet-address/sdk/v1/emails` with the header `X-API-Key: your brand API key` and a JSON body:

```json
{
  "to": "jane@example.com",
  "template_slug": "password-reset",
  "variables": { "name": "Jane", "reset_link": "https://..." }
}
```

Without a template, send `subject` and `body` (HTML) instead. Other fields: `text_body`, `from_name`, `from_email`, `reply_to`, `tags`, `meta` and `attachments`.

**Size.** A request can be up to 8 MB. Attachments travel as base64, which adds a third, so that is about 6 MB of files in all. A larger request is refused with HTTP status 413. Your mail server can have a lower limit of its own; the answer then says the message is too large. Outlet sends a few requests over 1 MB at a time and the rest wait their turn; one that waits a minute is answered with HTTP status 429, and wasn't sent, so send it again a little later.

**Show everyone a group email went to.** Each request sends to one person, the `to` address, and that is the only address the email shows. When you send the same email to several people, one request each, add `display_to` and `display_cc` so everyone sees the whole group and can reply to all:

```json
{
  "to": "jane@example.com",
  "display_to": ["Jane Doe <jane@example.com>", "sam@example.com"],
  "display_cc": ["Kim <kim@example.com>"],
  "subject": "Friday's plan",
  "body": "<p>See you at noon.</p>"
}
```

These two fields only set what the **To** and **Cc** lines show. Nothing is delivered to the addresses in them, and the email still goes to `to` only, so send one request for each person.

- Each address is `name@example.com` or `Name <name@example.com>`, up to 50 in both lists together.
- Accented letters and other scripts are fine in names and in the part after the @, but not in the part before it.
- Without `display_to`, the **To** line shows `to`. When the group has only Cc people, send `"display_to": []` with `display_cc`, and the email has no **To** line.
- For someone in Bcc, send `display_to` as everyone else gets it and leave that person out of both lists. Nothing in the email then shows their address.

The answer has a `message_id` and a `status`: `queued`, `sent`, `failed`, `suppressed` (the person bounced, complained, is blocked or is on the suppression list, so it wasn't sent) or `limited` (over the pathway's limit; try again later).

Outlet's **Settings** (on the **Brands** screen, under your initial at the top right), **API** tab, shows the base address and code examples in cURL, Node.js, Python, Go, PHP and SMTP.

## Send over SMTP

Many apps and plugins can already send email over SMTP. Outlet can receive it and send it on.

**This needs the person who runs your Outlet server**: SMTP is off until `SMTP_ENABLED=true` is set on the server.

Then, in your app's email settings:

| Setting | Value |
| --- | --- |
| Host | your Outlet address |
| Port | 587 (or the server's `SMTP_PORT`) |
| Encryption | STARTTLS |
| Username | the brand's slug, such as `acme` |
| Password | the brand's API key |

The brand's **Settings**, **SMTP** tab shows these for your brand. Messages can be up to 25 MB with up to 100 recipients. The brand's From address is used, whatever From your app sets.

**Headers your app can set.** Outlet reads these `X-Outlet-` headers from each message, and the brand's **Settings**, **SMTP** tab lists them with examples:

- `X-Outlet-Type`: `transactional` (the default) or `marketing`. Marketing mail goes through the brand's marketing pathway, needs `X-Outlet-List`, and gets an unsubscribe link and one-click unsubscribe headers.
- `X-Outlet-List`: for marketing mail, the slug of the list the person subscribed to. Someone who isn't an active subscriber of it isn't sent to.
- `X-Outlet-Template`: send one of your transactional templates by slug. Its subject and body replace the message's.
- `X-Outlet-Track`: `opens,clicks` (the default), or `none`.
- `X-Outlet-Tags`: comma-separated tags recorded with the send.
- `X-Outlet-Meta-` followed by a name, such as `X-Outlet-Meta-Order-ID`: your own data, recorded with the send.

## Common problems

- **"Missing API key"** or **"Invalid API key"**: the `X-API-Key` header is missing or the key was regenerated.
- **"Template '(slug)' not found"** or **"is inactive"**: check the slug on the **Transactional** page, and that the template is active.
- **"Subject is required when not using a template"**: send `template_slug`, or both `subject` and `body`.
- **"Not sent: the message is too large"**: your mail server, or Amazon SES (10 MB), doesn't take an email that size. Send smaller files, or a link to them.
- **Status `suppressed`**: the person bounced, complained, is blocked or is on your suppression list. Check **Blocklist**, and see [Troubleshooting](/help/troubleshooting) to unblock someone.
- **SMTP "invalid credentials"**: the username must be the slug of the same brand the API key belongs to.
- **Nothing arrives**: see [Troubleshooting](/help/troubleshooting).

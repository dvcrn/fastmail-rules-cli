# fastmail-sieve

`fastmail-sieve` is a small CLI for managing Fastmail mail rules and Sieve
scripts through Fastmail's JMAP endpoints.

Fastmail rule and Sieve writes usually need browser-session authentication, not
a normal API token. The easiest setup is to copy a Fastmail network request as a
curl command from your browser devtools and let the CLI extract the bearer token,
cookie, and related headers.

## Install

From this repo:

```sh
go install .
```

For one-off use without installing:

```sh
go run . --help
```

## Authenticate

In the Fastmail web app, open browser devtools, find a rules or Sieve JMAP
request, and copy it as curl. Save it, then run:

```sh
fastmail-sieve login --file auth.curl
```

The CLI writes auth to your OS config directory, under
`fastmail-sieve/auth.json`. A project-local `.auth.json` also works and takes
precedence.

You can also pass auth directly:

```sh
fastmail-sieve --curl-file auth.curl rules list
FASTMAIL_TOKEN=... FASTMAIL_COOKIE=... fastmail-sieve rules list
```

To inspect extracted auth without saving it:

```sh
fastmail-sieve extract-curl --file auth.curl
fastmail-sieve extract-curl --file auth.curl --format env
```

## Rules

List rules:

```sh
fastmail-sieve rules list
fastmail-sieve rules list --json
```

Show one rule:

```sh
fastmail-sieve rules get --id RULE_ID
fastmail-sieve rules get --id RULE_ID --json
```

Create a simple rule from flags:

```sh
fastmail-sieve rules create \
  --name "Newsletters" \
  --from news@example.com \
  --move-to Inbox/Newsletters \
  --mark-read \
  --stop
```

Add or update rules from JSON:

```sh
fastmail-sieve rules add --file examples/dummy-rule.json
fastmail-sieve rules update --id RULE_ID --file patch.json
```

Other rule commands:

```sh
fastmail-sieve rules rename --id RULE_ID --name "New name"
fastmail-sieve rules enable --id RULE_ID
fastmail-sieve rules disable --id RULE_ID
fastmail-sieve rules delete --id RULE_ID
```

Mailbox arguments such as `--move-to` accept either a mailbox ID or a mailbox
path like `Inbox/Alerts`.

## Sieve Scripts

Print the assembled Sieve script:

```sh
fastmail-sieve sieve get
```

Print raw JSON or one Sieve section:

```sh
fastmail-sieve sieve get --json
fastmail-sieve sieve get --part rules
```

Update a section from a file or stdin:

```sh
fastmail-sieve sieve update --part end --file examples/dummy-end.sieve
pbpaste | fastmail-sieve sieve update --part rules
```

Edit a section in `$VISUAL` or `$EDITOR`:

```sh
fastmail-sieve sieve edit --part rules
```

Valid Sieve parts are `require`, `start`, `blocked`, `middle`, `rules`, and
`end`. The CLI validates the assembled script before saving changes.

## Write Auth Refresh

If Fastmail rejects a write with `forbidden` or `needsSudo`, capture a fresh
browser curl from Fastmail and run `login` again:

```sh
fastmail-sieve login --file fresh-auth.curl
```

Some Fastmail writes need a sudo token. To get one, open the Sieve menu in the
Fastmail interface and save a change. Fastmail will ask for your password; the
request created by that password prompt is the one that creates the sudo token.
Copy that `/auth/sudo` request as curl and replay it:

```sh
fastmail-sieve sudo --file sudo.curl
```

This updates the saved auth file with refreshed session cookies.

# Deploy kam

This guide is for a team that runs its own kam. It uses the Docker Compose file in `deploy/compose.yaml`. The
[guide.md](guide.md) has more on each feature; this page covers what you need to run it.

## What you need

- A Linux server with Docker and Docker Compose v2. kam, its database and the migrations all run in containers.
- A copy of this repository on the server, for the Compose file.
- A name for kam with HTTPS, such as `kam.example.org`, and a reverse proxy in front of it (Caddy, nginx, Traefik).
  kam allows plain HTTP only on `localhost`. Slack, the code hosts, passkeys and web push all need HTTPS.
- For Slack and code-host webhooks: Slack and your code hosts must be able to reach that name from the internet.
- Optional: an S3-compatible bucket for attachments and backups (AWS S3, MinIO, Cloudflare R2, Backblaze B2, SeaweedFS).
- Optional: an SMTP server or Amazon SES for email.
- Optional: an API key for Claude, to use Pilot's AI features.

You do not need Go, Node or Java on the server. It downloads a published image, for amd64 or arm64. To run kam as built
from your own copy of the code, see [Build it yourself](#build-it-yourself).

## What runs

`deploy/compose.yaml` starts three services:

| Service | What it does |
|---|---|
| `db` | Postgres 16 with pgvector. Its data is in the `kam-data` volume |
| `migrate` | Runs `kam migration up` once, then stops. It brings the database to the newest schema |
| `kam` | Runs `kam serve`: the web app, the API, webhooks and all background work. Listens on `127.0.0.1:8080` |

`kam` starts only after `migrate` has finished without an error, and only with a [secret key](#the-secret-key).

## First start

1. Get the code:

   ```sh
   git clone <your kam repository> kam
   cd kam
   ```

2. Make a secret key for this kam, and keep a copy of it somewhere safe. [The secret key](#the-secret-key) says more.

   ```sh
   openssl rand -base64 32
   ```

3. Create `.env` in the root of the repository. Git ignores this file. Choose a long random database password. In
   `DATABASE_URL`, percent-encode any character of it that is not a letter or a digit.

   ```sh
   POSTGRES_PASSWORD=change-me
   DATABASE_URL=postgres://kam:change-me@db:5432/kam?sslmode=disable
   KAM_SECRET_KEY=the key you just made
   KAM_ORIGIN=https://kam.example.org
   KAM_VERSION=0.1.0
   ```

   `KAM_VERSION` is one of the [releases](https://github.com/saurabh-git-dev/kam/releases), without the `v`. Without it, kam
   runs the newest stable version that the server has downloaded.

4. Start it:

   ```sh
   docker compose --env-file .env -f deploy/compose.yaml up -d
   ```

5. Point your reverse proxy at `127.0.0.1:8080`. For example, with Caddy:

   ```text
   kam.example.org {
       reverse_proxy 127.0.0.1:8080
   }
   ```

   Pilot's answers arrive line by line. If they appear all at once, turn off response buffering in the proxy for
   `/api/`.

6. Check that it is up:

   ```sh
   curl -i http://127.0.0.1:8080/api/health
   ```

   It answers `204` when kam reaches its database.

The commands below write `docker compose --env-file .env -f deploy/compose.yaml` in full. You can make a shell alias for it.

## The secret key

kam seals the keys and tokens it saves with `KAM_SECRET_KEY`: those of Slack, code hosts, AI, web push, webhooks, sign-in
providers and backups, and people's authenticator apps. It is 32 random bytes as base64. kam does not start without it.

**Make it once**, for a new kam:

```sh
openssl rand -base64 32
```

On Windows, `openssl` comes with Git.

Or make it in your browser, on [kam's website](https://saurabh-git-dev.github.io/kam/#secret-key): the key never leaves
that page. For a production server, use a command on the server itself.

**Where it goes.** Put it in `.env` as `KAM_SECRET_KEY=…`, or let your secret manager set that variable for the `kam`
container. If several servers run kam on the same database, all of them need the same key.

**Keep it safe.** Keep a copy in a password manager, apart from the backups: backups don't contain the key. Whoever has the
key and the database can read the saved keys and tokens.

**Don't replace it.** The database remembers a fingerprint of the key, which doesn't give the key away. With another key
kam refuses to start, and says so in the log. Set the key it had before, and it starts again.

### If the key is lost

The keys and tokens saved with it can't be read any more. Everything else is still there. Make a new key, put it in `.env`,
and see what has to be entered again. This changes nothing yet:

```sh
docker compose --env-file .env -f deploy/compose.yaml run --rm --no-deps kam secret-key accept
```

Then accept the new key and start kam:

```sh
docker compose --env-file .env -f deploy/compose.yaml run --rm --no-deps kam secret-key accept --yes
docker compose --env-file .env -f deploy/compose.yaml up -d
```

- Root gets the same list in the inbox. Enter those keys and tokens again in **Settings**. Remove a GitLab, Gitea or
  Forgejo host and connect it again. For a webhook, make a new secret.
- kam still asks people with an authenticator app for their second step, but can't check the app's codes. They sign in
  with a recovery code or another second step, and set up the app again. Someone who manages people can also choose
  **Reset two-step sign-in** on their account, and `kam account reset` on the server lets anyone back in, as under
  [The first admin](#the-first-admin).

### Move over from integration.key

Older versions kept the key in a file, `integration.key`. Keep using that key, as base64. Read it **before** you update:

```sh
docker compose --env-file .env -f deploy/compose.yaml exec -T kam cat /var/lib/kam/integration.key | base64 -w0
```

Put the result in `.env` as `KAM_SECRET_KEY`, then update. At the first start kam checks that the key opens something it
saved. If you updated already, the file is still in the old volume:

```sh
docker run --rm -v deploy_integration-keys:/key debian:bookworm-slim base64 -w0 /key/integration.key
```

Once kam runs, and the key is stored safely, remove that volume: `docker volume rm deploy_integration-keys`. A kam that runs
without Docker kept the file in `.kam-data`.

## Environment variables

`internal/platform/config/config.go` is the only place that reads them. `deploy/compose.yaml` passes the ones in the first three
tables to the `kam` container. To set another one, add a second Compose file with an `environment:` entry for the
`kam` service, and pass it with a second `-f`.

### Required

| Variable | What it does |
|---|---|
| `POSTGRES_PASSWORD` | Password of the `kam` database user. Used by the `db` service |
| `DATABASE_URL` | How kam and the migrations reach Postgres. With the bundled database: `postgres://kam:PASSWORD@db:5432/kam?sslmode=disable` |
| `KAM_SECRET_KEY` | Seals the saved keys and tokens: base64 of 32 bytes, as `openssl rand -base64 32` makes it. See [The secret key](#the-secret-key) |
| `KAM_ORIGIN` | The address people open, such as `https://kam.example.org`, without a path. It must be HTTPS, except on `localhost`. kam builds every link, sign-in return address and webhook address from it. Default: `http://localhost:8080` |

### Server

| Variable | What it does |
|---|---|
| `KAM_TRUSTED_PROXIES` | Addresses of your reverse proxy, such as `172.16.0.0/12`, comma-separated. Without it, every request seems to come from the proxy, and sign-in limits lock out everyone together |
| `KAM_LISTEN` | Address and port to listen on. The image sets `0.0.0.0:8080` |
| `KAM_LOG_FORMAT` | `json` writes one JSON object per log line, for a log collector. Not passed by `compose.yaml` |
| `KAM_RELEASE_CHECK` | `off` (or `false`) stops kam from asking GitHub for its newest release, so no call leaves the server for it. On by default. See [New releases](guide.md#new-releases) |
| `KAM_CONTENT_SECURITY_POLICY` | `enforce` (default) or `report-only`. kam tells the browser to load and run only what comes from kam. With `report-only` the browser blocks nothing, and writes what it would block to its console |

### Email

Without email, kam works, but people can't get password links or notifications by email.

| Variable | What it does |
|---|---|
| `KAM_EMAIL_PROVIDER` | `smtp` or `ses`. Empty means `smtp` when `KAM_SMTP_ADDR` is set |
| `KAM_EMAIL_FROM` | Sender address. `KAM_SMTP_FROM` also works |
| `KAM_SMTP_ADDR` | Host and port, such as `smtp.example.org:587` |
| `KAM_SMTP_TLS` | `starttls`, `tls` or `none`. Empty means `tls` on ports 465 and 2465, else `starttls` |
| `KAM_SMTP_USER`, `KAM_SMTP_PASSWORD` | If the server asks for them |
| `KAM_SES_REGION` | Region of Amazon SES, such as `eu-west-1` |
| `KAM_SES_ACCESS_KEY`, `KAM_SES_SECRET_KEY` | Keys of a user that may only call `ses:SendEmail` |
| `KAM_SES_SESSION_TOKEN`, `KAM_SES_ENDPOINT` | Optional: temporary keys, a private endpoint |

### Attachments

Without these, attachments are off. Create the bucket first; kam never creates buckets.

| Variable | What it does |
|---|---|
| `KAM_S3_ENDPOINT` | S3 endpoint without the bucket or a path, such as `https://s3.example.org` |
| `KAM_S3_BUCKET` | A private bucket |
| `KAM_S3_ACCESS_KEY`, `KAM_S3_SECRET_KEY` | Keys with `s3:PutObject`, `s3:GetObject` and `s3:DeleteObject` on the bucket's objects |
| `KAM_S3_REGION` | Signing region. Default `us-east-1` |
| `KAM_S3_ADDRESSING` | `path` (default) or `virtual`, for providers that put the bucket in the host name |
| `KAM_S3_SESSION_TOKEN` | Optional, for temporary keys |

### Commands and development only

| Variable | What it does |
|---|---|
| `KAM_DEV_GITHUB_RELAY_URL` | Development: a relay address for GitHub webhooks |
| `KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN`, `KAM_SLACK_COMMAND_RELAY_ENABLED`, `KAM_SLACK_INTERACTION_RELAY_ENABLED` | Development: a tunnel for Slack when kam runs on `localhost`. A deployment with a public HTTPS name does not need them |

## The first admin

Open `https://kam.example.org` within 30 minutes of the start. A new kam shows its setup page, and the first person to
make an account there becomes Root:

1. Start new, or restore a backup from S3.
2. Your name, email address and a password.
3. Your team's name, logo and time zone, a test email, the first project, and the first people. You can skip one of
   these, or all of them, and do it later in **Settings**. The start page lists what is left until it is done or you dismiss the list.

Afterwards, give the role Root to a second person under **Settings → People**, so nobody is locked out. Root's password opens
everything, so add a second step under **Settings → Sign-in and security**. **Settings → General** can require one.

**Who can set it up.** For those 30 minutes, anyone who can reach the address could make that first account, so set kam up
right after you start it, or let only yourself reach it until you have. After 30 minutes setup is locked. To open it
again, restart kam:

```sh
docker compose --env-file .env -f deploy/compose.yaml restart kam
```

Once there is a Root, setup is closed. A kam that has accounts and lost its Root never opens like this: it writes a setup
code to its log at every start, and `/setup` asks for the newest one:

```sh
docker compose --env-file .env -f deploy/compose.yaml logs kam | grep "setup code"
```

To let anyone who is locked out back in, Root included, give their account a new password from the server:

```sh
docker compose --env-file .env -f deploy/compose.yaml exec kam kam account reset admin@example.org
```

It asks for the new password twice, or takes it with `--password`. It also resets their two-step sign-in, lets the
account have a password and ends their sessions. It resets only people, not machine, bot or system accounts. When the
account may not have a password, it says so and asks first; `--yes` agrees without asking. When password sign-in is off
for everyone, the reset warns, and this turns it on:

```sh
docker compose --env-file .env -f deploy/compose.yaml exec kam kam enable password-login
```

People sign in with a password by default. Add Google, GitHub or any OpenID Connect provider under
**Settings → Sign-in methods**. The return address the form shows is under `KAM_ORIGIN`.

## Database, migrations and backups

### Migrations

The `migrate` service runs every new migration at each `up`. Migrations only go forward. To go back to an older
version, restore a backup made before the upgrade.

To run them by hand:

```sh
docker compose --env-file .env -f deploy/compose.yaml run --rm migrate
```

### Backups from Settings

Root sets up backups under **Settings → Backups**. kam writes the whole database to S3 every 12 hours by
default. Files can be copied to the backup storage as well.

**The backup file is not encrypted.** Anyone who can read the storage can read items, comments and pages. Keep the bucket
private and turn on its server-side encryption. Saved keys and tokens in the backup stay locked with `KAM_SECRET_KEY`.

The backup does not contain `KAM_SECRET_KEY`. Keep it apart from the backups: to read the saved keys and tokens after a
restore, the new server needs the same key. kam says whether it fits before it restores.

[Versions](guide.md#backups-and-restore) says which kam can restore which backup.

### Open a backup

A backup is a normal ZIP file, such as `kam-20260131-120000.zip`. Get it from the bucket and unpack it with any program:

- `manifest.json` says when it was made, by which version of kam, and which tables and how many rows are in it.
- `tables/` has one CSV file for each table, such as `tables/work_items.csv` and `tables/people.csv`. They are UTF-8, with the
  names of the columns in the first line. Nothing between two commas means no value, and `""` means empty text.

Spreadsheet programs open the CSV files. **Careful:** they hold text that people wrote, and a program such as Excel may take a cell
that starts with `=` for a formula. If it asks, don't enable content, links or formulas.

These are not in the backup:

- The files that people attached. The file backup has those.
- `KAM_SECRET_KEY`. Saved keys and tokens are in the CSV files, but locked with it.

To restore, use the ZIP as kam made it. kam refuses one in which files are missing or were added.

### Backups with pg_dump

You can also back up by hand:

```sh
docker compose --env-file .env -f deploy/compose.yaml exec -T db pg_dump -U kam -d kam -Fc > kam-$(date +%F).dump
```

Keep the file somewhere safe and off the server, and `KAM_SECRET_KEY` in another place: without it, the saved keys and tokens
in the dump can't be read. Back up the attachment bucket too.

### Restore a pg_dump

Set `KAM_SECRET_KEY` to the key of the kam that the dump is from. Then stop kam, replace the database, and start again:

```sh
docker compose --env-file .env -f deploy/compose.yaml stop kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db dropdb -U kam --force kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db createdb -U kam kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db pg_restore -U kam -d kam --no-owner < kam-2026-01-31.dump
docker compose --env-file .env -f deploy/compose.yaml up -d
```

`up` runs the migrations again, so a dump from an older version is brought up to date. A dump from a newer version
does not work with older code.

For a backup from Settings that is too large for the browser, copy it to the server, stop kam and run
`kam restore FILE`. It changes nothing without `--yes`. With another `KAM_SECRET_KEY` than the
backup was made with it stops. `--without-saved-keys` goes on, and the saved keys and tokens are lost.

## Slack

Slack sends commands and events to kam, so kam needs its public HTTPS name. kam puts these addresses, under
`KAM_ORIGIN`, into the Slack app for you:

- `/api/webhooks/slack/commands`
- `/api/webhooks/slack/events`
- `/api/webhooks/slack/interactions`

In **Settings → Integrations → Slack**, an admin:

1. Chooses **Create Slack app**. Slack opens with the app manifest from `deploy/slack/manifest.yaml`, with the addresses
   above filled in. Create the app, then copy its **Client ID**, **Client Secret** and **Signing Secret** into kam.
   Or give kam a refresh token from **Your App Configuration Tokens** at api.slack.com/apps, and it creates the app itself.
2. Chooses **Install Pilot** and approves it in Slack.

Each person then links their account with `/kam connect` in Slack, or signs in with Slack from kam. If
`KAM_ORIGIN` changes later, choose **Update Slack app** (it needs the refresh token) so Slack gets the new addresses.

## Code hosts

Each person links their own account under **Settings → Linked Accounts** and sees only the repositories it can read.

### GitHub

GitHub uses a GitHub App that kam registers for you:

1. In **Settings → Integrations**, enter your GitHub user or organization and a name for the App, then choose
   **Create GitHub App**. Leave **Public webhook URL** empty: kam uses `KAM_ORIGIN/api/webhooks/github`.
2. Approve the App on GitHub. GitHub makes the webhook secret and gives it to kam, which stores it sealed.
3. Choose **Install GitHub App** and pick the repositories.

The App reads issues, pull requests, contents and checks. For sign-in with GitHub, register a separate OAuth App: see
[Sign-in](#the-first-admin).

### GitLab, Gitea and Forgejo

In **Settings → Integrations**, under **GitLab** or **Gitea and Forgejo**, an admin enters the host's address and a token,
then chooses repositories. kam adds a webhook to each repository, pointing at `KAM_ORIGIN/api/webhooks/code/...`.

| Host | Admin's token | Each person's token |
|---|---|---|
| GitLab | `api`, and Maintainer of the projects | `read_api` |
| Gitea, Forgejo | Shown next to the token field | Shown next to the token field |

A self-hosted host must be allowed to call kam. Gitea and Forgejo block local network addresses unless
`ALLOWED_HOST_LIST` allows them. GitLab has a setting for outbound requests to the local network.

### A public address or a tunnel

Webhooks need an address the sender can reach. If kam has a public HTTPS name, nothing more is needed. If kam runs
inside a private network, make only `/api/webhooks/` public, for example with a reverse proxy rule or a tunnel such as
Cloudflare Tunnel, and keep the rest private. For GitHub, enter that public address as **Public webhook URL**.

## Email and web push

- **Email** is set with the variables above. **Settings → Email** shows the provider and the last failure, and sends a test.
- **Web push** is set up under **Settings → Web push** with a contact email; kam makes the signing key itself.
  **Settings → Channels** turns it, email and Slack on or off for everyone. Each person then chooses **Enable on this browser** under **Settings → Notifications**. Push needs
  HTTPS, and kam must be able to reach the browsers' push services over HTTPS.

## Claude and AI

AI is off at first, and nothing runs AI on its own: only when someone asks.

1. Under **Settings → Integrations**, add an API key for Claude. You can add OpenAI too, and several keys for one provider.
   Keys are stored sealed.
2. Under **Settings → Pilot AI**, turn AI on. Set the spending limits: by default $2 per person per day and $50 per
   month for the whole kam.
3. Each project's admins choose under **Project settings → Pilot AI** what Pilot may read there.

kam must be able to reach the provider's API over HTTPS. Only the items and pages needed for a question are sent, and
text that looks like a password or key is left out first.

## Upgrade

1. Back up, as above.
2. Read the notes of the [releases](https://github.com/saurabh-git-dev/kam/releases) since yours. **Breaking Changes** say what
   you have to do.
3. Set the new `KAM_VERSION` in `.env`, then:

   ```sh
   git pull
   docker compose --env-file .env -f deploy/compose.yaml up -d
   ```

Compose downloads the new image, runs `migrate`, and starts `kam` only when the migrations worked. If they fail, the old
data stays, and the error is in `docker compose ... logs migrate`.

## Build it yourself

Add `deploy/compose.build.yaml` to run this copy of the code instead of a published version:

```sh
docker compose --env-file .env -f deploy/compose.yaml -f deploy/compose.build.yaml up --build -d
```

## Health and logs

| Check | What it says |
|---|---|
| `GET /api/health` | `204` while kam reaches its database, `503` when it does not |
| `GET /api/ready` | Also `503` when no background work ran in the last three minutes |
| **Settings → Background work** | For Root: when each kind of background work last ran, failures in a row, the last error |

```sh
docker compose --env-file .env -f deploy/compose.yaml ps
docker compose --env-file .env -f deploy/compose.yaml logs -f kam
```

Errors under **Settings → Background work** have addresses and secrets taken out.

## Security

- **Secrets stay out of Git.** Keep `.env` out of the repository and readable only by the people who run kam.
- **Keys and tokens in Settings are sealed** with `KAM_SECRET_KEY`: Slack, code-host and AI keys, webhook secrets,
  provider secrets. Anyone with the database and the key can open them, so keep the key apart from backups.
- **No credentials in the store.** When kam reads code, files or messages, it skips files such as `.env` and key files,
  and removes values that look like passwords or keys before it stores or sends anything.
- **Backups are readable** for anyone who can read their storage: see [Backups from Settings](#backups-from-settings).
- **HTTPS everywhere.** kam refuses an `KAM_ORIGIN` without HTTPS, except on `localhost`. Serve the web app
  and `/api` from one name.
- **Keep port 8080 private.** `compose.yaml` binds it to `127.0.0.1`; only the reverse proxy should reach it. Set
  `KAM_TRUSTED_PROXIES` to the proxy's addresses.
- **Visibility follows the source.** People see a Slack channel's threads or a repository's code only if they can open
  them there.
- **Give Root to two people**, and require a second sign-in step under **Settings → General**.

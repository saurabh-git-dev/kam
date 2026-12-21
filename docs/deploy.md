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

`kam` starts only after `migrate` has finished without an error. The `integration-keys` volume holds
`/var/lib/kam/integration.key`, the key that seals every secret kam stores. Back it up together with the database.

## First start

1. Get the code:

   ```sh
   git clone <your kam repository> kam
   cd kam
   ```

2. Create `.env` in the root of the repository. Git ignores this file. Choose a long random database password. In
   `DATABASE_URL`, percent-encode any character of it that is not a letter or a digit.

   ```sh
   POSTGRES_PASSWORD=change-me
   DATABASE_URL=postgres://kam:change-me@db:5432/kam?sslmode=disable
   KAM_ORIGIN=https://kam.example.org
   KAM_VERSION=0.1.0
   ```

   `KAM_VERSION` is one of the [releases](https://github.com/saurabh-git-dev/kam/releases), without the `v`. Without it, kam
   runs the newest stable version that the server has downloaded.

3. Start it:

   ```sh
   docker compose --env-file .env -f deploy/compose.yaml up -d
   ```

4. Point your reverse proxy at `127.0.0.1:8080`. For example, with Caddy:

   ```text
   kam.example.org {
       reverse_proxy 127.0.0.1:8080
   }
   ```

5. Check that it is up:

   ```sh
   curl -i http://127.0.0.1:8080/api/health
   ```

   It answers `204` when kam reaches its database.

The commands below write `docker compose --env-file .env -f deploy/compose.yaml` in full. You can make a shell alias for it.

## Environment variables

`internal/platform/config/config.go` is the only place that reads them. `deploy/compose.yaml` passes the ones in the first three
tables to the `kam` container. To set another one, add a second Compose file with an `environment:` entry for the
`kam` service, and pass it with a second `-f`.

### Required

| Variable | What it does |
|---|---|
| `POSTGRES_PASSWORD` | Password of the `kam` database user. Used by the `db` service |
| `DATABASE_URL` | How kam and the migrations reach Postgres. With the bundled database: `postgres://kam:PASSWORD@db:5432/kam?sslmode=disable` |
| `KAM_ORIGIN` | The address people open, such as `https://kam.example.org`, without a path. It must be HTTPS, except on `localhost`. kam builds every link, sign-in return address and webhook address from it. Default: `http://localhost:8080` |

### Server

| Variable | What it does |
|---|---|
| `KAM_TRUSTED_PROXIES` | Addresses of your reverse proxy, such as `172.16.0.0/12`, comma-separated. Without it, every request seems to come from the proxy, and sign-in limits lock out everyone together |
| `KAM_LISTEN` | Address and port to listen on. The image sets `0.0.0.0:8080` |
| `KAM_DATA_DIR` | Folder of `integration.key`. The image sets `/var/lib/kam`, the `integration-keys` volume |
| `KAM_LOG_FORMAT` | `json` writes one JSON object per log line, for a log collector. Not passed by `compose.yaml` |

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

### Read once, then in Settings

Older versions read sign-in settings from the environment. The first start copies them into **Settings → Sign-in
methods** and ignores them after that. A new deployment can leave them empty and set up providers in Settings.

`KAM_LOCAL_LOGIN`, `KAM_OIDC_ISSUER`, `KAM_OIDC_CLIENT_ID`, `KAM_OIDC_CLIENT_SECRET`, `KAM_OIDC_MODE`,
`KAM_KEYCLOAK_ROLE_CLIENT`, `KAM_KEYCLOAK_ADMIN_ROLES`, `KAM_KEYCLOAK_MEMBER_ROLES`.

### Commands and development only

| Variable | What it does |
|---|---|
| `KAM_ACCOUNT_PASSWORD` | Password for `kam account add`. Set it only for that command |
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

To make an existing account Root from the server, or to let a locked-out Root back in:

```sh
docker compose --env-file .env -f deploy/compose.yaml exec kam kam account root admin@example.org
```

It prints a link to choose a password, which works once, for an hour.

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

Root sets up backups under **Settings → Backups**. kam writes the whole database, encrypted with a passphrase you
choose, to S3 every 12 hours by default. It includes `integration.key`, so a backup opens on another server. Files can
be copied to the backup storage as well. Keep the passphrase safe: without it, no backup can be restored.

### Backups with pg_dump

You can also back up by hand. Copy both the database and the key: without the key, Slack, GitHub, AI and other
secrets in the database can't be opened.

```sh
docker compose --env-file .env -f deploy/compose.yaml exec -T db pg_dump -U kam -d kam -Fc > kam-$(date +%F).dump
docker compose --env-file .env -f deploy/compose.yaml exec -T kam cat /var/lib/kam/integration.key > integration.key
```

Keep both files somewhere safe and off the server. Back up the attachment bucket too.

### Restore a pg_dump

Stop kam, replace the database, put the key back, and start again:

```sh
docker compose --env-file .env -f deploy/compose.yaml stop kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db dropdb -U kam --force kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db createdb -U kam kam
docker compose --env-file .env -f deploy/compose.yaml exec -T db pg_restore -U kam -d kam --no-owner < kam-2026-01-31.dump
docker compose --env-file .env -f deploy/compose.yaml run --rm --no-deps -T --entrypoint sh kam -c 'cat > /var/lib/kam/integration.key' < integration.key
docker compose --env-file .env -f deploy/compose.yaml up -d
```

`up` runs the migrations again, so a dump from an older version is brought up to date. A dump from a newer version
does not work with older code.

For an encrypted backup from Settings that is too large for the browser, copy it to the server, stop kam and run
`kam restore FILE`. It asks for the passphrase and changes nothing without `--yes`.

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

Each person then links their account with `/pilot connect` in Slack, or signs in with Slack from kam. If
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
- **Web push** starts off. An admin turns it on under **Settings → Web push** with a contact email. kam makes the
  signing key itself. Each person then chooses **Enable on this browser** under **Settings → Notifications**. Push needs
  HTTPS, and kam must be able to reach the browsers' push services over HTTPS.

## Claude and AI

AI is off at first, and nothing runs AI on its own: only when someone asks.

1. Under **Settings → Integrations**, add an API key for Claude. You can add OpenAI or OpenRouter too, as fallbacks.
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
- **Keys and tokens in Settings are sealed** with `integration.key`: Slack, code-host and AI keys, webhook secrets,
  provider secrets. Anyone with the database and the key can open them, so protect backups like the server.
- **No credentials in the store.** When kam reads code, files or messages, it skips files such as `.env` and key files,
  and removes values that look like passwords or keys before it stores or sends anything.
- **HTTPS everywhere.** kam refuses an `KAM_ORIGIN` without HTTPS, except on `localhost`. Serve the web app
  and `/api` from one name.
- **Keep port 8080 private.** `compose.yaml` binds it to `127.0.0.1`; only the reverse proxy should reach it. Set
  `KAM_TRUSTED_PROXIES` to the proxy's addresses.
- **Visibility follows the source.** People see a Slack channel's threads or a repository's code only if they can open
  them there.
- **Give Root to two people**, and require a second sign-in step under **Settings → General**.

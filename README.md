<p align="center">
  <img src="ui/public/logo.svg" width="96" alt="kam logo">
</p>

<h1 align="center">kam</h1>

<p align="center">/kaːm/ · <em>"kaam"</em>, "work"</p>

<p align="center"><strong>One place for your team's work and knowledge.</strong><br>
Self-hosted. Slack stays where you talk; kam keeps the record.</p>

<p align="center">
  <a href="https://saurabh-git-dev.github.io/kam/"><img src="docs/media/kam-teaser.jpg" width="720" alt="kam: board, search, your logo. Click to open the website."></a><br>
  <sub>🌐 <a href="https://saurabh-git-dev.github.io/kam/">Website, video and live demo</a></sub>
</p>

> [!NOTE]
> **The live demo runs only in your browser.** Your data stays on your device.
> Some features are switched off there, but you can still look around freely.
> To use every feature, [host kam yourself](#-get-started).

## 💡 What is kam?

kam keeps a team's projects, tasks, wiki pages and decisions in one database, linked to the Slack threads where they
were discussed and to the code that carries them out. Anyone can look things up across all of it: on the web, in Slack,
or from a coding agent.

Its assistant, **Pilot**, answers in Slack and on the web. It works without AI by default, and uses AI only when someone
asks for it.

You run kam on your own server. Your data stays with you.

**Built for small teams and growing businesses:** simple from day one, with no user limit as you grow.

## ✨ Features

**📋 Plan the work**
- Projects with work items: statuses, priorities, labels, assignees, start and due dates
- Board, list, calendar and timeline views; saved views; drag to reorder or reschedule
- Cycles, modules, templates, archive and export
- Search across every project you can open
- Import from Trello, Jira, Asana, Linear, GitHub and any CSV file, with a preview that Pilot can help to match

**📝 Write it down**
- A wiki with versions, and several people writing at once
- Markdown with formulas, diagrams and drawings, also in descriptions and comments
- Attachments up to 200 MB, kept in your own S3-compatible storage

**💬 Work from Slack**
- Look up items with `/pilot ATL-42` or plain words
- Create an item from a message, or link a thread to one
- Post status changes back into the thread, only when you ask
- Personal notifications in Slack, by email or as browser push

**🤖 Pilot, the assistant**
- Finds items, pages and threads without AI
- With AI turned on, it can answer questions, plan work and write summaries using Claude, OpenAI or Google Gemini
- AI runs only when someone asks; keys are stored encrypted, and passwords or keys found in text are left out first

**🔗 Connect your code**
- GitHub, GitLab, Gitea and Forgejo: link issues, branches and pull requests to work items
- Coding agents such as Claude Code and Codex use kam through MCP

**🔒 Safe by design**
- People only ever see what they're allowed to see, everywhere: web, Slack, MCP and Pilot
- Data brought in from Slack or a repository keeps the visibility it had there
- Roles, two-step sign-in (app, passkey or email) and single sign-on with any OpenID Connect provider, Google or GitHub
- kam is its own OAuth server for apps, machine accounts and bots
- History of every settings change; backups to S3, and restore
- Webhooks, and a calendar feed of your work

**🎨 Make it yours**
- Set your workspace's name and logo under **Settings → General**. The logo replaces kam's everywhere: the sidebar,
  the sign-in pages, the browser tab and the installed app.

## ⚖️ How kam compares

✅ built in · ⚠️ partly, on a paid plan or in a second product · ❌ not available · 🔜 planned

| Feature | kam | Plane | Linear | Jira |
|---|---|---|---|---|
| **Plan the work** | | | | |
| Items with status, priority, labels, assignees, dates | ✅ | ✅ | ✅ | ✅ |
| Board and list views | ✅ | ✅ | ✅ | ✅ |
| Calendar view | ✅ | ✅ | ❌ | ✅ |
| Timeline view | ✅ | ✅ Gantt | ✅ | ✅ |
| Cycles or sprints | ✅ cycles | ✅ cycles | ✅ cycles | ✅ sprints |
| Grouping above items | ✅ modules | ✅ modules, epics | ✅ projects, initiatives | ✅ epics |
| Blockers between items | ✅ | ✅ | ✅ | ✅ |
| Saved views | ✅ | ✅ | ✅ | ✅ filters |
| Item templates | ✅ | ✅ | ✅ | ⚠️ |
| Automation rules | 🔜 webhooks today | ⚠️ paid | ✅ | ✅ |
| Time tracking | 🔜 | ⚠️ paid | ❌ | ✅ |
| Import from other trackers | ✅ Trello, Jira, Asana, Linear, GitHub, CSV | ✅ | ✅ | ✅ |
| Export a whole project | ✅ zip with JSON and Markdown | ✅ | ✅ CSV | ✅ |
| **Write it down** | | | | |
| Wiki | ✅ | ✅ Pages | ⚠️ documents inside projects | ⚠️ Confluence, a separate product |
| Page versions | ✅ | ✅ | ✅ | ⚠️ in Confluence |
| Several people writing at once | ✅ | ✅ | ✅ | ⚠️ in Confluence |
| Formulas, diagrams, drawings in Markdown | ✅ | ⚠️ | ⚠️ | ⚠️ |
| Attachments in your own storage | ✅ S3-compatible, up to 200 MB | ✅ when self-hosted | ❌ | ❌ |
| **Slack** | | | | |
| Look items up from Slack | ✅ | ✅ | ✅ | ✅ |
| Create an item from a message | ✅ | ✅ | ✅ | ✅ |
| Link a thread to an item and keep the record | ✅ | ⚠️ | ✅ synced threads | ⚠️ |
| Personal notifications in Slack | ✅ | ✅ | ✅ | ✅ |
| **Assistant and AI** | | | | |
| Search and lookup without AI | ✅ Pilot | ✅ search | ✅ search | ✅ JQL |
| AI answers, planning, summaries | ✅ only when asked | ✅ Plane AI | ✅ | ✅ Rovo |
| Bring your own model key | ✅ Claude, OpenAI or Gemini | ⚠️ when self-hosted | ❌ | ❌ |
| MCP server for coding agents | ✅ | ✅ | ✅ | ✅ |
| **Code** | | | | |
| Link branches and pull requests to items | ✅ | ✅ GitHub, GitLab | ✅ GitHub, GitLab | ✅ GitHub, GitLab, Bitbucket |
| Gitea and Forgejo | ✅ | ❌ | ❌ | ❌ |
| **Access and safety** | | | | |
| Roles and per-project access | ✅ | ✅ | ✅ | ✅ |
| Imported data keeps its source's visibility | ✅ | ❌ | ❌ | ❌ |
| Two-step sign-in and passkeys | ✅ | ⚠️ | ✅ | ✅ |
| Single sign-on | ✅ OIDC, Google, GitHub | ⚠️ SAML or OIDC paid | ⚠️ SAML paid | ⚠️ SAML paid |
| OAuth apps, machine accounts, bots | ✅ | ⚠️ | ✅ | ✅ |
| Webhooks and API | ✅ | ✅ | ✅ | ✅ |
| History of settings changes | ✅ | ⚠️ paid | ⚠️ paid | ⚠️ paid |
| **Running it** | | | | |
| Self-hosted | ✅ the only way | ✅ | ❌ | ⚠️ Data Center, being retired |
| Hosted for you | ❌ | ✅ | ✅ | ✅ |
| Open source | ✅ MIT | ✅ AGPL | ❌ | ❌ |
| Backup and restore you control | ✅ to S3 | ✅ when self-hosted | ❌ | ⚠️ |
| Your own name and logo | ✅ | ⚠️ | ❌ | ⚠️ |
| Native mobile apps | 🔜 installable web app today | ✅ | ✅ | ✅ |

As of December 2026. Spotted a mistake? Please open an issue.

## 🚀 Get started

Set `POSTGRES_PASSWORD` and `DATABASE_URL` in your shell (the database host is `db`, user and database `kam`). Make a secret
key, **keep it somewhere safe**, and use the same one at every start:

```sh
openssl rand -base64 32
export KAM_SECRET_KEY=...
docker compose -f deploy/compose.yaml up -d
```

Then open `http://localhost:8080` within 30 minutes and follow the steps. The first account is the administrator.
[docs/deploy.md](docs/deploy.md) is the full guide: settings, Slack, code hosts, backups and upgrades.

## 🛠️ Develop

kam needs Go and Postgres; the web app needs Node with pnpm, and Java to generate its API client. After cloning:

```sh
go generate ./...                                # the Go code of the queries, not in git
cd ui && pnpm install && pnpm generate           # the API description and the web app's client, not in git
```

`docs/guide.md` says how to run kam against your own database, and [ui/README.md](ui/README.md) the web app's scripts.

## 📚 Docs

| Doc | What |
|---|---|
| [docs/deploy.md](docs/deploy.md) | How to run your own kam: Compose, settings, backups, Slack, code hosts, upgrades |
| [docs/guide.md](docs/guide.md) | Each feature in detail: Slack, Pilot, code hosts, sign-in, roles, backups, email |
| [docs/releases.md](docs/releases.md) | How a new version is released, and which tests run when |
| [docs/layout.md](docs/layout.md) | Where the code lives, for developers |
| [docs/routes.md](docs/routes.md) | Every API address and the file that answers it |
| [ui/README.md](ui/README.md) | The web app |

Local planning documents, such as the product design, live in the Git-ignored `.progress/` directory.

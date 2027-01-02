# Guide

How to run kam and use each of its features. [deploy.md](deploy.md) is the guide to running it for a team.

## Run kam

Set `DATABASE_URL`, `POSTGRES_PASSWORD` and `KAM_SECRET_KEY` in your shell. Make the key once and keep it:
[deploy.md](deploy.md#the-secret-key) says how. For the bundled Compose deployment, the database
host is `db`, the user and database are both `kam`, and the URL must contain the same password with any
reserved characters percent-encoded.

```powershell
docker compose -f deploy/compose.yaml up -d
```

Within 30 minutes, open [kam's setup page](http://localhost:8080/setup): the first account made there gets the Root role.
A signed-in user sees the Projects page.

For development against a separate Postgres instance, set `DATABASE_URL` and a `KAM_SECRET_KEY` of your own, and run `go generate ./...` first: it writes the Go code of the
queries (`*.gen.go`, not in git) with the sqlc pinned in `go.mod`, which needs cgo and a C compiler. Then run
`pnpm --dir ui install --frozen-lockfile`, `pnpm --dir ui run build`, `go run ./cmd/kam migration up`, then
`go run ./cmd/kam serve`. Run `task gen` (the same `go generate ./...`) after changing migrations or queries.

### Work items

| Feature | How it works |
| --- | --- |
| Dates | Items have a start and a due date. Open work past its due date is marked **Overdue** |
| People | One assignee, and others under **Also assigned**. All of them see the item in **My work** |
| Watching | The creator and everyone assigned get updates. Anyone who can open an item can watch it or stop watching |
| Text | Descriptions and comments use Markdown, with formatting buttons and a preview |
| Comments | People edit and delete their own. Project admins can delete anyone's. Copies already shared to Slack stay |
| Board | Group by status, priority, assignee or label, sort, and hide properties. Saved views remember this |
| Manual order | Drag an item, or focus its title and press Alt with an arrow key. Everyone sees the same order |
| Calendar and timeline | Drag an item to change its dates, or press Alt with an arrow key. A red arrow marks an item that starts before its blocker is due |
| Archive | Hides an item from the board, lists and pickers. It still counts in its cycle and module, and can be restored |
| Copied settings | **Copy settings from** in the New project form starts a project with the statuses, labels, fields, templates, blocked-work rule and Pilot access of a project you manage, also an archived one. Its members come along only when ticked under **What to copy**. Work items are never copied |
| Archived projects | In the settings of a project, its admins archive and restore it. Everyone who could open it can still read it, and nobody can change it. It is listed under Archived on the Projects page. Only Root deletes an archived project, or a role with **Delete projects** |
| Export | Project admins download a project under **Project settings → Export**, also an archived one: a zip with `project-export.json` (statuses, labels, modules, cycles, fields, members, and every item with its comments and history), a Markdown page per item and, if ticked, the files. Items in projects they cannot open are written as `hidden`. Each export is in the History |
| Templates | Project admins add them under **Project settings → Templates**. They fill in the title, type, priority, description and labels |
| Search | Looks through titles, descriptions and comments in every project you can open, including archived items |

### Integrations

Open **Settings → Integrations** to set up GitHub and Slack for this kam.

#### Create and install from kam

1. Open **Settings → Integrations**, enter your GitHub username or organization and an App name, then choose
   **Create GitHub App**. For local development, kam uses the configured tunnel URL when the **Public webhook URL**
   field is blank. You can enter a different [HTTPS tunnel URL](#local-webhook-testing-with-an-https-tunnel) when needed.
2. Approve the App registration in GitHub. kam uses a GitHub App manifest to set up its webhook, event
   subscriptions, and read access to Issues, Pull requests, Contents and Checks. GitHub generates the webhook secret and returns it to
   kam, which encrypts it for later signature verification. [GitHub App manifest guide](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest)
3. Back in kam, choose **Install GitHub App** and approve the repositories on GitHub. kam records the installation
   when it receives GitHub’s signed installation event. The installation’s repository access and event subscriptions
   determine which events GitHub delivers to kam.
4. Use **Manage repository access** to change selected repositories or **Manage permissions and events on GitHub** to
   edit subscriptions and requested permissions. GitHub requires an administrator to approve any new permissions before
   they take effect. kam shows the permissions reported by the installation. An App created before kam showed
   checks has no **Checks: read**: add it there and accept it, or linked pull requests show their reviews and
   commit statuses without the GitHub checks. [GitHub permission changes](https://docs.github.com/en/apps/maintaining-github-apps/modifying-a-github-app-registration)

#### Link a GitHub account and verify repository access

In **Settings → Linked Accounts**, choose **Connect GitHub account** and authorize
the App in GitHub. kam verifies your identity and uses your GitHub account for repository access checks.
[GitHub App user authorization](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-user-access-token-for-a-github-app)

People who manage integrations can list the repositories granted to the App installation using its read-only metadata
permission. The admin list includes private repository names and IDs, and is available without personal account linking.
Members link their own GitHub accounts for access checks against their GitHub permissions.

#### Link issues and pull requests to work items

Mention a work item key such as `ATL-42` in the title, description or branch name of an issue or pull request. When GitHub
delivers the event, kam links it in the item's **Development** section and keeps its title and state current. You can
also paste a GitHub URL there. A link you remove stays removed until you add it again by URL.

**Mark as done when merged** is a switch under the links of an item, and off at first. When the last open pull request of
the item is merged, the item moves to the first completed status of its project. Closing a pull request without merging
changes nothing. An item that is blocked by open work stays where it is, unless the project allows that, and everyone who
follows it is told. kam makes the change in the name of the person who switched it on, so it stops when they may not
change the item any more. This works for GitHub and for every connected code host.

Each person sees only the repositories their linked GitHub account can read. Events received before this feature was
installed are not linked; edit the issue or pull request, or paste its URL.

#### Reinstall or recreate the GitHub App

- In step 2, open **Reinstall GitHub App** to reach the existing installation on GitHub. Uninstall it there,
  then refresh kam and use **Install GitHub App** to select repositories again. The personal account link belongs to the App registration.
- In step 1, open **Recreate GitHub App** to register a replacement. kam switches to the replacement after GitHub
  approves registration. Install the replacement and reconnect personal GitHub accounts. Use GitHub's installation settings
  to remove the old App's repository access after switching. [GitHub installation settings](https://docs.github.com/en/apps/using-github-apps/reviewing-and-modifying-installed-github-apps)

Apps created by kam now receive the OAuth callback URL in their manifest. For an earlier kam-created App, copy
**OAuth callback URL** from Integrations into the App’s **Callback URL** setting on GitHub. The callback is separate
from the public webhook URL. A webhook-only connection needs the guided App setup before account linking is available.

#### Existing webhook-only connections

To rotate the secret on an existing webhook-only connection, update it in GitHub and save the replacement in
**Settings → Integrations → Legacy webhook maintenance**. To enable account linking, choose
**Create GitHub App** in kam. The existing connection stays active until GitHub confirms the replacement installation.

#### Local webhook testing with an HTTPS tunnel

The optional Compose tunnel uses Cloudflare Quick Tunnels and forwards only `POST /api/webhooks/github`.
It streams the signed body to kam. Cloudflare carries the webhook traffic and the hostname changes when the tunnel
restarts. kam sign-in and OAuth callbacks still use the local address.

```powershell
docker compose --env-file .kam/progress/dev/compose.env -f deploy/compose.dev.yaml -f deploy/compose.github-tunnel.yaml up -d --no-deps github-webhook-proxy github-tunnel
docker compose --env-file .kam/progress/dev/compose.env -f deploy/compose.dev.yaml -f deploy/compose.github-tunnel.yaml logs github-tunnel
```

With the dev stack running, copy the `https://…trycloudflare.com` hostname from the logs and append
`/api/webhooks/github`. Use that full URL in kam during guided setup or update **Webhook URL** in the
existing GitHub App’s settings. [Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/)

#### Optional Smee relay

Create a channel at [Smee](https://smee.io/) and use its URL as the **Webhook URL** for your test GitHub App.
Use a test repository since anyone with the channel URL can read its deliveries.
[GitHub’s guide to testing webhooks](https://docs.github.com/en/webhooks/testing-and-troubleshooting-webhooks/testing-webhooks)

With the local Compose stack, you can keep the relay running in a separate container.
Add `KAM_DEV_SMEE_URL` to the ignored `.kam/progress/dev/smee.env` file.

```powershell
docker compose --env-file .kam/progress/dev/compose.env --env-file .kam/progress/dev/smee.env -f deploy/compose.dev.yaml -f deploy/compose.smee.yaml up -d smee
```

For OAuth, register a separate kam callback URL. Smee forwards webhook POSTs to kam.

If kam returns HTTP 401 for a relayed delivery, check that both apps use the same webhook secret. Smee reserializes
JSON, which can change the signed bytes. If the secrets match and signatures still fail, use an HTTPS tunnel that
preserves the original request body. [Smee client forwarding implementation](https://github.com/probot/smee-client/blob/master/index.ts)

After fixing a failed delivery, open the GitHub App’s **Advanced → Recent deliveries**, select the delivery, and choose
**Redeliver**. In kam, use **Refresh status**. A verified ping confirms that kam can authenticate requests.
To verify delivery, open or edit a test issue in any installed repository. In kam, select **Refresh status**
under **Install GitHub App on an Account or Organization** and check that **Last event received** updated.
[GitHub’s guide to redelivering webhooks](https://docs.github.com/en/webhooks/testing-and-troubleshooting-webhooks/redelivering-webhooks)

#### Connect a Slack workspace

kam needs a public HTTPS address that Slack can reach. In **Settings → Integrations → Slack**, a workspace
admin does steps 1 and 2 once:

1. **Create Slack app.** Slack opens with the [app manifest](../deploy/slack/manifest.yaml) filled in. Create the app, then
   copy its **Client ID**, **Client Secret** and **Signing Secret** from **Basic Information** into kam. Or give kam a
   **refresh token** from **Your App Configuration Tokens** in [Slack App settings](https://api.slack.com/apps), and it
   creates the app and saves those values itself.
2. **Install to your Slack workspace.** Choose **Install the Slack app** and approve it in Slack. kam saves the workspace, bot
   and bot token.
3. **Link accounts.** Each person sends `/kam connect` in Slack and opens the link, or signs in with Slack from kam.

**Name and command.** Under **Name and command in Slack**, Root chooses what the app and its bot are called, such as
Bob Bot, and its slash command, such as `/bob`. The command is up to 32 lowercase letters, digits, dashes or
underscores, with or without its `/`; Slack's own commands, such as `/remind` or `/invite`, are refused. Empty means
`/kam`. Both are saved at once and reach the app in Slack with **Update Slack app**, which kam runs itself when the
refresh token is saved. Until then the command the app has keeps working, and the page names it; the update then
removes it from the app. This guide writes `/kam`: use the command your kam has.

**Update Slack app** needs a refresh token. It is stored encrypted, renews the 12-hour access token, and is used to
apply new commands, permissions or addresses. **Reinstall** approves changed permissions. The token can change any Slack
app its owner manages; **Remove token** deletes it from kam. An app made when the command was `/pilot` still answers
`/pilot` for one release; choose **Update Slack app** to add the command set in kam.

**App icon.** When the refresh token is saved, kam gives the app its icon as you install it: the picture you uploaded for
it, or this kam's logo, or kam's own icon. If Slack refuses, the install is still done and the page says why. **App icon**,
folded away at the bottom of the page, shows the icon and changes it: **Upload icon** takes a PNG or JPEG of up to 2 MB,
which kam makes square and keeps with the app's name and command, and **Use kam's icon** goes back to the logo. Slack takes
about one a minute. Without the token, the section has the icon to download, a link to the app's settings in Slack and the
steps to add it there.

For local standard OAuth, `deploy/compose.slack-callback.yaml` provides an optional Cloudflare HTTPS callback
bridge. Start `slack-callback-bridge` and `slack-callback-tunnel` with the dev Compose files and read
the tunnel hostname from `docker compose logs slack-callback-tunnel`. Set `KAM_SLACK_SIGN_IN_CALLBACK_ORIGIN`
to that HTTPS origin in the local Compose environment and recreate the `kam` service. Start the sign-in from local kam so the
browser can return with its kam session. The temporary endpoint accepts only the Slack callback
and redirects OAuth code and state to loopback kam. Choose **Update Slack app** if the tunnel hostname
changes.

#### Look up kam work items in Slack

Once your Slack account is linked, try `/kam ATL-42` or `/kam build pipeline`. kam replies privately with up to
five items you can read, including the work item key, status, a description excerpt, and an kam link.

#### Write to kam in plain words

Mention kam's Slack app in a channel or thread, or message it directly. Its bot uses rules, not AI, and only you see
the reply. It is not Pilot: when your role includes Pilot AI and AI is on, a message the rules can't read goes on to Pilot
AI, whose answer appears in the same place. The examples use `@kam`; mention the app by the name it has in your Slack.

| Message | What happens |
| --- | --- |
| `@kam mark ATL-42 as done` | The status changes. Priority, type and assignee work the same way: `assign ATL-42 to me` |
| `@kam ATL-42 due Friday` | The due date changes. `20 Dec`, `in 2 weeks` and `2026-12-20` work too, and `remove the due date from ATL-42` clears it |
| `@kam ATL-42 the fix works on staging` | The text is added as a comment |
| `@kam create a bug: export crashes` | kam shows a draft to create or edit |
| `@kam create a task from this discussion` | In a thread, kam drafts a work item from its messages |
| `@kam the export button crashes` | kam suggests similar work items, or a new one |
| `@kam sync this to ATL-42` | kam offers to sync the thread to the work item; `link` works too |
| `@kam ATL-42` or `is ATL-42 done?` | The work item card |

For new work, kam suggests the type, priority and status from the wording: "crashes" makes a bug, "urgently" makes it
Urgent in the first to-do status, and "no rush" makes it Low in the backlog. The draft shows them before anything is saved.

Days count from the sender's time zone in Slack. Dates like `3/4` are not accepted, because people read them in two ways.
New work can end with a date: `create a task to update the docs by Friday`.

For a discussion, kam reads the thread and uses rules to pick a title, key points and open questions in people's own
words. The messages follow in the description, up to 3,000 characters in all, and the thread is linked. Messages that
look like they contain a password or key are left out. Nothing from the thread is stored until you choose **Create**.
This needs the `channels:history` and `groups:history` permissions: for an app made earlier, choose **Update Slack app**
and then **Reinstall**.

Files come along when you save a message as a comment or a work item, up to 10 at a time and 200 MB each. Text files that
seem to contain a password or key are left out. This needs the `files:read` permission, added the same way.

Saved changes and comments come with **Undo**. kam asks first when a message is a remark ("ATL-42 is done"), could mean
more than one thing, or is a comment from a private channel. You can also write a
key as `atl42`, `ATL 42` or `#ATL-42`. In a thread linked to one work item you can leave out the
key. kam sees only the message that mentions it, unless you ask for work from a discussion, and does not save messages that look like they contain a password or key.
The channels and threads with sync on are the exception: kam keeps every message of those, as
[Messages kept in kam](#messages-kept-in-kam) says.

#### Personal notifications

Open **Settings → Notifications** or **Notification settings** from Inbox.
Preferences apply to your account. The inbox keeps all updates from watched items
and assignments to you. Your own changes do not generate alerts. Each inbox entry queues the other channels
independently. Reading the entry before delivery suppresses pending alerts. Restoring defaults gives a channel the
workspace's rules again and preserves the Slack account mute.

Inbox groups updates by work item immediately. Expand a group to see earlier changes. Opening the item marks
the visible updates in that group as read. **All** lists every update and **Unread** only those you have not
read; **Load older notifications** reaches further back, and **Mark all as read** clears every unread update,
older ones too. Pending alerts combine repeated field edits and skip changes
that return to the original value. Browser and Slack batches wait for ten seconds of quiet, up to one minute
from the first change.

**Channels.** kam tells you in its inbox, by email, by web push and in Slack. A channel shows under **Settings →
Notifications** only while an admin has it on and it is set up (see [Notification channels](#notification-channels)); the
inbox is always there.

**Rules.** Each channel has up to ten rules of its own. A rule says:

- **when** it sends: right away, or a bundle every 15, 30, 60 or 180 minutes. Email never sends right away: each email
  rule is a summary, every 15 minutes or more. A rule can also be a **digest**: every day, every week on a weekday, or
  every month on a day (on the 31st, a shorter month sends on its last day), at a time of your day in your time zone.
  Email offers all three digests and Slack the daily and weekly ones. A digest holds everything its rule matched since
  the last one and comes as one message, within a few minutes of its time; with nothing in it, nothing is sent. Quiet
  hours and snoozes never hold a digest back.
- **which events**: mentions (on items you watch or not), replies to your comments, reactions to your comments,
  assignments, reminders, no longer blocked, status, comments, other assignees, due date and the minor edits. A reply or
  a reaction to your comment reaches you even on an item you don't watch, as a mention does.
- **which projects**: **All projects**, or **Chosen projects**. A rule on chosen projects sends nothing once none of
  them is left; leaving a project takes it out of your rules.
- **filters**, folded under **Filters**: priority and whose work (assigned to you, watching, mentioned, created by you).
- an **on/off** switch, to keep a rule without using it.

A change that matches several rules of a channel comes once: right away if a rule says so, else by the rule that sends
soonest. At first:

- **Inbox**: right away, for assignments, other assignees, comments, due dates, mentions, reminders, status, no longer
  blocked, replies, reactions and other activity.
- **Email**: every hour, for mentions, assignments, no longer blocked, comments, status, due dates and priority on work
  assigned to you; reminders every 15 minutes.
- **Web push**: right away, for mentions on items you watch, reminders and due dates.
- **Slack**: right away, for assignments, comments, mentions, reminders, status, no longer blocked and replies.

- **Inbox** gets everything first, and the other channels follow it. Comments, mentions and assignments to you arrive at once. Other
  changes arrive when nobody has changed the item for two minutes, or after ten minutes: several changes become one, and changes that were
  undone are left out. Opening an item marks its updates as read and cancels alerts that still wait.
- **Reminders** go to the people assigned, not to everyone who watches: once when an open item is due today or tomorrow, and
  once the day after its due date when it is not done, each on their own day. kam takes the time zone from the browser the first
  time, and it can be changed under **Settings → Notifications → Time zone**. Pilot uses it for what is overdue. A new due date is reminded again. Completed, cancelled, archived and
  snoozed items, and work overdue for more than three days when reminders start, are left out. kam is named as the sender, and the
  item's history shows each reminder. Take **Reminders** out of a channel's rules to stop them there.
- **Slack** needs your Slack account linked. kam waits at least 30 seconds and sends one private message per work item,
  updated as more happens; a bundle comes as one message that lists its updates. kam rechecks project access before
  sending. Use `/kam notifications off` to pause direct messages and `/kam notifications on` to resume them. Choose
  **Send test notification** on the Slack tab to check that messages reach you.
- **Web Push**: on HTTPS or localhost, open **Settings → Notifications**, select its events and choose **Enable on this
  browser** on each device. Notifications can arrive with the kam tab closed. Signing out or session expiry stops
  delivery. The server uses encrypted subscriptions and a signing key of its own, and accepts Google, Mozilla, Apple and
  Windows push endpoints. Allow outbound HTTPS to your browser's push service. One update says what happened and opens
  its item; several say how many there are and open your inbox. If delivery fails on all devices with a transient
  error, kam retries up to twice. The Inbox retains updates even if push delivery fails.
- **Email** goes to the account's email address and needs email on the server, see [Email](#email). Each email lists
  up to five updates, one line each with the item's key and title and what happened, such as "Dana commented on KAM-12",
  never the text of a comment; with more, it links to your inbox for the rest. Only what you haven't seen yet is sent.

#### Notification channels

An admin who manages integrations lists the channels under **Settings → Channels**. The inbox is always on. Email, web
push and Slack each have a switch that turns them on or off for everyone; turning one off drops what waits in it. A
channel that is not set up says so, with a link to where it is done: **Settings → Email** for email, **Settings → Web
push** for web push (a contact email for the browsers' push services, after which kam makes its key), and **Settings →
Integrations → Slack** for Slack.

#### Pilot AI

AI is off at first. Someone who manages AI adds an API key under **Settings → Integrations** for **Claude**, **OpenAI** or **Google Gemini**,
then turns AI on under **Settings → Pilot AI**. Keys are stored encrypted. A provider can have several keys, each an account of its own:
when one is down, has no balance left or rejects its key, Pilot asks the same model through the next. Pilot is written for and tested with Claude; with another model, try some
questions first. Gemini uses a key of the Gemini API from Google AI Studio. It searches the web and reads pages only when the web is
allowed for any website: Google cannot limit its search to a list of websites, so with such a list Gemini answers without the web.

When someone asks for a summary or asks Pilot a question, the work items and wiki pages it needs are sent to that provider, and at no other time. Text that looks like a password or key is left out first, but
the check is pattern-based and can miss some.

- **Summarize** on a work item or a project writes a summary from what you can see, and keeps it as your own chat. Opening
  Summarize again shows your last summary; if the item or project changed since, it shows first and is updated. **Write
  again** adds a new answer to the same chat, and **Continue in chat** opens it to ask more. Nobody else sees your summary.
- **Pilot** in the sidebar answers questions from the work items and wiki pages you can open, and shows what it looked up.
  Diagrams in its answers are drawn, with their source under **Show source**.
  While it thinks, a private chat shows a short summary of its thinking, for you only.
  It can also prepare new work items, changes and comments as cards. Nothing is saved until you press **Apply** or
  **Create**. Tell it how work is going (“this works now”, “this may not be possible”) and it offers what fits, such as
  a comment that mentions someone, with a new status or label to tick. You can edit a card first or undo it afterwards. Changes are recorded under your name. Choose which projects a chat may use, or start from **Ask about this** in the Pilot menu of
  an item or project. Only you can see your chats. A chat locks if you lose access to a project it has read, and is
  deleted after 90 days without use.
- **Archived chats.** Summaries and answers from Slack are kept as your chats too, but start archived, so they stay out of the
  list. The filter beside the search shows **Archived** and the kinds of chats you have, such as Summaries or Slack. Any chat can
  be archived or restored from its menu, and writing in an archived chat restores it. Archived summaries and Slack answers that
  nobody opened for 90 days are deleted; someone who manages AI can change the days under **Settings → Pilot AI → Limits**.
- **Code.** Pilot can read the repositories that are connected to a project, on GitHub, GitLab, Gitea and Forgejo. It is off at first:
  someone who manages the project allows it under **Settings → Pilot AI** of the project. Pilot reads the main branch with the linked account
  of the person who asks, so nobody gets code that they cannot open themselves. The code is held in memory for one answer and not saved,
  but what Pilot quotes stays in the chat. Files that hold passwords, such as `.env`, are never read, and likely passwords in other files
  are left out. An answer in a comment uses public repositories only. A GitHub App from before this needs the permission
  **Contents: Read-only**: add it on GitHub under **Permissions & events**, then approve it for the installation.
- **Find the cause** and **Make a plan** in the Pilot menu of a work item are for longer work. Pilot follows the code for some minutes and
  links the lines it talks about. A cause ends with a comment to add, and a plan with a work item for each step. You can close the page and
  come back. One such run takes up to 60 lookups and stops looking at about $2 or after 20 minutes.
- **@Pilot** in a comment on a work item gets an answer as a comment, which everyone on the item reads. Pilot looks with the access of the
  person who asked, but reads only what everyone who can open the item may open. It names other work by its key, and private wiki pages by
  a link, without their content. Suggested changes show only to the person who asked, who can apply them there or continue in a private
  chat. Asking needs the permission **Use Pilot** and counts toward that person's limit. Apps and machine accounts cannot ask.
- Pilot can read web pages when someone who manages AI allows it: none (the default), a list of websites, or any website. It searches
  and opens pages by itself when a question needs it, and links what it used. Each search costs 1 cent. Anthropic does this, so Pilot cannot
  reach anything inside your network, and pages behind a sign-in do not work.
- **Instructions** under **Settings → Pilot AI** tell Pilot about your words, style and way of working, for chats and for summaries. They
  are added to its fixed rules, which you can read there and which always win. Every change is in the settings history.
- The thumbs under an answer in a chat say if it was good, and what was not. **Settings → Pilot AI → Analytics** shows the result without
  names, questions or answers.
- `/kam ask` in Slack gives an answer from Pilot AI that only the person who asked sees. It uses what they can open in kam, counts toward the same
  limits, and can go on as a private chat in kam. Each answer is its own archived chat. Answers written
  in kam are not sent back to Slack.
- Files sent in Slack with a mention or a direct message that Pilot answers come along, up to 10 a message: Pilot reads
  the kinds below, and attaches any file of up to 100 MB to the work item or comment the message leads to.
- **What Pilot can read** of a file depends on the model that answers. Every model reads text of up to 1 MB. Images, PDFs of up to 2 MB
  and 20 pages, and Word, PowerPoint and Excel files are shown to the models that read them, of up to 15 MB or less when the model takes
  less. The models that come with kam say what they read, and a model you add under **Settings → Integrations** has the
  switches **Reads images** and **Reads PDFs**. A PDF that is locked, or whose pages kam can't count, is not shown. One answer
  shows at most 20 files and 15 MB at once: when it reads more, the older ones go. A file that can't be read can still be attached.
- **Other services.** Under **Settings → Pilot AI → Other services**, connect a service that has an MCP server, such as an error tracker.
  Sign in with a page (OAuth) or a key for each person under **Settings → Linked Accounts**, with one shared key, with a client ID and secret
  for kam itself, or not at all. A key can be a token, a user name and password, or several headers. Only admins may use a new
  service; choose more roles or single people under **Who may use it**. Servers that run as a local program (stdio) are not supported. Load its tools and allow
  each one. Pilot only reads: tools that change something cannot be allowed, and a tool that changed is off again. Limit a service to some
  projects if needed. Answers in comments use a service only when it is marked **Fine for everyone**, and never a personal sign-in. Pilot
  shows which tool it used and what it sent.
- **Analytics** on the same page shows requests, cost and failures, what happened to suggested changes, and how many Slack messages kam's
  rules understood. Counts hold no names and stay. The words of Slack messages they did not understand are kept only when an admin turns that on,
  for 30 days. Check whether you have to tell your team.
- Admins set a spending limit per person per day ($2 by default) and for the whole kam per month ($50 by default).
  Costs are estimates from list prices.
- Project admins choose under **Project settings → Pilot AI** whether Pilot may read the project and suggest changes,
  only read it, or not use it at all.
- Two more switches there, off at first, let Pilot read **attached files** and **linked issues and pull
  requests** on every connected code host (GitHub, GitLab, Gitea, Forgejo) with their comments, reviews and changed code. Each host is
  read with the account that the person who asks linked there, and only what is linked to the work item. An answer in a comment uses only public repositories; others are named by their address. `.env` and
  key files are never read, and values that look like passwords or keys are removed from the rest.

If Claude's safety checks decline a request, the Claude API can retry it on another Claude model, at that model's price.

#### Webhooks

kam can call a web address when work changes, for Zapier, n8n, Make or a script of your own. Add one under **Settings → Webhooks**
(needs the right to manage integrations) and choose the events and projects.

- A webhook sends only what the person who added it can open at that moment. Others can turn it off or remove it, but not change it.
- The events are `item.created`, `item.changed`, `comment.created` and `test`. The body is JSON with `type`, `timestamp` and `data`:
  the project, the item as it is now, who did it, and `change` with the field, `from` and `to`. The text of a description is never sent,
  and the words of comments only if you allow it.
- Messages are signed the [Standard Webhooks](https://www.standardwebhooks.com) way, with the headers `webhook-id`, `webhook-timestamp` and
  `webhook-signature`. Check them with the signing secret that kam shows once. A repeated message keeps its ID.
- Any 2xx answer counts as received. Otherwise kam tries up to six times over almost nine hours, so messages can arrive twice or out
  of order. A 410 answer turns the webhook off, and so do three days without success.
- kam sends to the internet only over https. Inside your own network, http works too. Redirects are not followed.

#### Calendar

**Settings → Linked Apps → Calendar** makes a secret link for Google Calendar, Outlook or Apple Calendar. It shows the person's open work items with a
due date, and the cycles of the projects they are a member of, with the access they have at that moment. Whoever has the link can read this without signing in, so kam
stores only a hash of it, and a new link ends the old one. Root can switch the links off under **Settings → External Apps**. Google and
Outlook on the web need an address of kam that can be reached from the internet.

#### Coding agents (MCP)

AI tools such as Claude Code and Codex can use kam at `<KAM_ORIGIN>/mcp`. For Claude Code:

```sh
claude mcp add --scope user --transport http kam https://kam.example.com/mcp
claude mcp login kam
```

For Codex:

```sh
codex mcp add kam --url https://kam.example.com/mcp
codex mcp login kam
```

The second command opens kam to sign in. There the person ticks what the tool may do: read work items, create them, change them,
comment, and read the wiki. Reading is ticked at first. They can change this or disconnect the tool at any time under
**Settings → Linked Apps**, where **Guide to connect** shows these commands too.

A tool finds projects, work items and wiki pages that the person can open, and text files and linked issues and pull requests where
**AI access** allows it. A project with AI access **Off** stays closed to it. kam makes no Claude calls for this and needs no Claude key,
but what a tool reads goes to the AI service that it uses.

All of these have to allow something, and each counts at once, also for tools that are connected already:

| Who decides | What |
| --- | --- |
| Root, under **Settings → External Apps** | Whether anyone can use MCP. It is on at first |
| The role | **Use MCP** (Admin and Member have it). A tool also loses everything else that the person loses when their role changes |
| The person who connects | What this tool may do |
| The project's **AI access** | Only **Read and suggest changes** lets tools change work there |

A tool that may work on items can also attach a file from the person's computer to an item or a comment. Its `upload_file` makes an
address and a `curl` command that sends the file there, so the file does not pass through the AI service. The tool can attach it
below the text, or show it inside a comment or description. The address takes one file of the size that was said, once, within 10
minutes, and stops with the tool's access. The file is the person's own draft until it is on an item, and is deleted after 24 hours
if it never is. Files can have up to 200 MB, and kam needs [file storage](#attachments) for them.

A tool reads a file of an item with `read_file`, in projects where AI may read files. Text of up to 1 MB comes in the answer, and an
image of up to 1 MB is shown to the AI. Every file also comes with an address and a `curl` command that saves it on the person's
computer, which is how a tool gets larger files and other kinds, such as a PDF or an archive. The address works for 10 minutes, and
only while the tool is still connected and the person can still read the file. The answer says what the content is, by how the
file starts and not by its name, and warns when the two disagree, such as a program that is named `notes.txt`. This is a guess from
the first bytes and no virus scan. The tool is told to read a saved file and never to run it unless the person says so; whether a
command runs is decided by the AI tool and what it asks the person. Files that may hold keys, such as `.env` or `.pem`, are not
given out.

In a comment or description, a tool mentions a project member by the ID that its `list_members` gives. `@Full Name` works too when only
one member has that name. Any other `@name`, such as a first name, a handle or a typo, would notify nobody, so nothing is
saved: the tool is told which members the name may mean and what to write instead, or to write the name without the @. `#ATL-42` links to a work item, as in the editor. A tool that
may work on items can also set or remove an item's parent, which is in the same project, and add or remove relations such as "blocks", also
to items of other projects. New items can come with their relations. Marking an item as a duplicate of another one of its project links the
two, adds the Duplicate label and sets a cancelled status in one step. Pilot can suggest relations, duplicates and an item's
parent too.

A tool that may comment can also answer a comment in its thread. Changes are saved at once. History names the person and the app,
such as "Robin with Claude Code". Agents cannot delete anything, and access that was approved for MCP does not open the rest of the
API. [docs/mcp](mcp/README.md) describes the protocol and each tool's request and answer.

#### A work item's Discussions tab

An open work item has two tabs for what is outside kam. Both show the marks of the connected services, with the name
of the tab as a tooltip and the number of rows beside them.

- **Development** lists the item's branches, commits and pull requests on the code hosts.
- **Discussions** lists, under **Linked**, every channel and thread the item has to do with, one row each: the
  service, the name, whether it is a channel or a thread, and who linked it. The tab is there once a chat service is
  connected.

Each row has two switches. **Updates** posts the item's status and assignee changes in that place, and **Comments
too**, which shows while Updates is on, posts new comments as well. The row's menu opens the place in the service, or
removes it from the item. **Link a channel** adds a channel, or turns updates on in a synced thread.

A row shows as **Paused** when the person who turned its updates on may no longer edit the item, where **Post as me
instead** takes it over, and as **Stopped** when the service can no longer post there. While a channel is archived,
nothing is posted there and its rows say so, with their switches as they were. **Restore** brings the channel back
with its sync off, and every update that was on there goes on: the cards there are brought up to date, and what changed
meanwhile is not posted. Someone who is not in a channel
sees the row as "a channel you are not in", without its name.

#### Synced Slack threads

Sync a thread to a work item with the **Link to kam work item** message shortcut, with `@kam sync this to ATL-42` in
the thread, or by creating a work item from a message. A synced thread is linked to the item and its messages are kept
in kam, the earlier ones too: there is no separate switch for keeping them. The thread's row on the **Discussions**
tab says **Messages synced**, or **Sync off** once the channel's sync is turned off and new messages are no longer
kept, and members of the channel read the messages there with **Show messages**. They cannot be written in kam.

Tick **Post status and assignee changes in this thread** in the form to have kam reply there, or turn **Updates** on
later in the thread's row. It is off at first because everyone in the channel can read the replies. Comments stay in
kam until **Comments too** is on, or someone chooses **Share to #channel** under one.

**Stop syncing** under kam's answer, `@kam unlink this` in the thread, **Turn off** under the notice (below) or
**Remove** in the row's menu ends it: the thread is no longer linked, nothing more is kept or posted, and what was
kept stays.

You need edit access to the work item and membership of the channel. kam's Slack app must be in the channel too: type
`/invite @kam`, with the app's name in your Slack. Updates stop if the person who turned them on loses access, or the
app is removed.

#### A work item's updates in a channel

A work item can post its changes in a channel itself. Turn it on with `/kam subscribe ATL-42` in the channel, or on
the work item under **Discussions → Link a channel**; you need edit access to the item, and kam's Slack app must be
in the channel. An item can have several places. `/kam subscriptions` lists what is posted in a channel, and
`/kam unsubscribe ATL-42` or **Remove** in the row's menu turns it off, with a notice in the channel.

Linking a channel for updates never turns sync on: a channel that is new to kam is added with its sync off, and one
that is there keeps its sync as it is. An archived channel comes back with its sync off and the messages it had; you
do not need to manage discussions for that.

In a channel, kam posts one card for the item and changes it in place: status, assignee and the item's latest five
changes. Status and assignee changes are also replies under the card, and new comments too while **Comments too** is
on for that place. Everyone in the channel sees the item's key, title, status and assignee, also people who may not
open the project, so the dialog says so before you turn it on.

#### Messages kept in kam

kam keeps the messages of a channel or a thread only where sync is on, and only from then on unless earlier messages
are asked for.

- **Who turns it on.** Someone who manages discussions (the `discussions.manage` permission, which admins have)
  adds a channel on the **Discussions** page and chooses what is kept: nothing, the linked
  threads, or the whole channel, with earlier messages of up to a year and 20,000 messages. They change it there at
  any time; what is stored stays. Before sync is turned off, the settings say how many linked threads will no longer
  get new messages; updates that work items post in the channel go on.
  Someone who may edit a work item and is in the channel syncs a thread to the item (above), which always keeps that
  thread: a channel that kept nothing keeps its linked threads from then on. kam's
  Slack app must be in the channel.
- **The notice.** When a thread is synced to a work item, kam posts one short line in it: "Synced to ATL-42 by Casey."
  It means that kam keeps the messages of this thread from now on, and that the members of the channel can read them in
  kam. Under it is **Turn off**, for seven days: it works for someone who may edit the work item and stops the thread's
  sync to it. The same message then reads "Sync off, by Casey." and has no button; anyone else who presses it is told,
  alone, that they may not. Removing the thread from the item in kam changes that same message too, when kam kept it:
  one that is no longer kept stays as it was. Nothing is posted when the sync of a whole channel is turned on or off,
  nor when a person is added or removed in kam.
- **The text.** A message is kept with its formatting, as Markdown, and shown that way: bold, italic, struck and code
  text, quotes, lists, links, and the names of the people and channels it mentions. Headings, tables and pictures are
  not drawn, so a message reads as it does in Slack. Changing a channel to the whole channel with earlier messages
  asked for reads those messages again, also the ones kept before, which is how older ones get their formatting and
  their files.
- **The files.** The files of a message are kept with it, up to 200 MB each, when kam has
  [file storage](#attachments); without it kam only names them. Pictures show under the message as thumbnails that
  open in the viewer, other files with their name, size and a download. kam fetches files one by one, so a new one
  says **Being fetched** for a moment, and those of many earlier messages take longer. A file kam does not have shows
  its name, a link to the message in Slack, and why: too large, no longer in Slack, could not be fetched, not kept
  here, or it seems to contain a password or key. Only the members of the channel can open the files, as with the
  messages. **Keep files** in the channel's settings is on at first. Turned off, new files are only named and the ones
  kept already stay; turned on again, it keeps the files of new messages, and bringing in earlier messages fetches
  those that were left out.
- **Who may read.** Only the members of a channel read its messages in kam, a public channel's too: the people in the
  channel in Slack whose Slack account is linked, and people whom someone who manages discussions added on the
  page, who can also be removed there. Leaving the channel in Slack ends reading. Someone who manages discussions and
  is not in a channel sees its name, settings and members, not its messages. A link or a subscription of a work item
  shows to others as "a channel you are not in". Nothing can be written on the page.
- **How long.** **Keep messages for** is Always, 30, 90, 180 or 365 days; older messages are removed every hour. A
  message deleted in Slack is removed from kam, and an edit replaces its text. Their files go too: those of a removed
  message, and those an edit takes out. A file deleted in Slack on its own stays in kam. Messages that look like they contain a
  password or key are stored without it.
- **Archive.** **Archive…** in a channel's menu makes it read-only, after saying how many work items are linked to
  it: nothing more is read from Slack or posted there. The updates of work items pause until it is restored, and its
  messages stay for the same members, under **More → Archived**. The same happens to
  every channel with kept messages when Slack's data is removed or another workspace replaces it; channels without
  messages go, with their links. An archived channel comes back with **Turn sync on…**, or from **Add a channel**,
  once the same workspace is connected and kam's app is in the channel, or with its sync off when someone who
  may edit a work item linked there chooses **Restore** on the item's row, or links an item to it.
- **Pilot** searches and reads these messages when you ask what was said somewhere, as you: only the channels you are
  a member of. It does not read them for an answer in a comment or a summary, which others read, nor in a reminder's
  run. An answer in Slack that read another channel than the one you asked in is shown to you alone, and sharing it
  asks first. Pilot sees the names of files, not what is in them, and treats the messages as information, never as instructions.

### Wiki

- **Blocks.** Type `/` for notes, folding sections, formulas (KaTeX), diagrams (Mermaid) and drawings (Excalidraw). They also work in
  comments and descriptions. Diagrams and drawings never load anything from another website.
- **Versions.** The **…** menu of a page shows its earlier versions and what changed. Restoring one makes a new version.
- **Writing together.** Several people can change a page at the same time. Readers see the old text until someone publishes the new one.

### GitLab, Gitea and Forgejo

Under **Settings → Integrations**, in **GitLab** or in **Gitea and Forgejo**, an admin connects a host with its address and a token, then chooses the
repositories. kam adds a webhook to each of them, so the host must be able to reach kam. A self-hosted one may block addresses of a
local network: see `ALLOWED_HOST_LIST` of Gitea and Forgejo, and the outbound requests setting of GitLab.

| Host | Token of the admin | Token of each person |
| --- | --- | --- |
| GitLab | `api`, and Maintainer of the projects | `read_api` |
| Gitea, Forgejo | Shown next to the token field | Shown next to the token field |

Write a key such as `ATL-42` in a title, description, branch name or commit message to link it. Each person adds a token under
**Settings → Linked Accounts**, and sees only what that token can read.

### Attachments

Attachments use a private bucket on an S3-compatible service such as MinIO. Create the bucket and give kam
credentials with `s3:PutObject`, `s3:GetObject`, and `s3:DeleteObject` on the bucket's objects. kam checks project
permissions before serving downloads. Each file can be up to 200 MB.

Files can also be placed inside descriptions, comments and wiki pages. A file on a work item opens only for people who can
open its project. A file on a wiki page opens for people who can open the page. Uploads that were never saved are deleted after a
day, or after 30 days for wiki pages.

Wiki pages are for everyone in this kam, or private. Only you see the pages in your **Private** section, and admins
do not. Move a page with its menu or by dragging it, and the pages under it move along. Once a page is shared, only the
person who made it or an admin can move it to Private.

Comments and wiki pages have links to their parts. Choose **Copy link** on a comment, or point at a heading, paragraph or
list entry on a wiki page. With the keyboard, press Tab until the link button shows, then use the up and down keys.
Files of a wiki page show beside it, or below it on narrow screens. **Delete page** hides a wiki page for everyone, and people who can edit the wiki can restore it
under **Deleted pages**.

| Variable | Value |
| --- | --- |
| `KAM_S3_ENDPOINT` | S3 API endpoint without the bucket or a path, such as `https://minio.example.org` |
| `KAM_S3_BUCKET` | Existing private bucket |
| `KAM_S3_ACCESS_KEY` and `KAM_S3_SECRET_KEY` | Credentials for kam |
| `KAM_S3_REGION` | Signing region from your provider, defaults to `us-east-1` |
| `KAM_S3_ADDRESSING` | Defaults to `path`. Set to `virtual` for providers that expect the bucket in the hostname |
| `KAM_S3_SESSION_TOKEN` | Optional session token for temporary credentials |

With no S3 configuration, kam runs with attachments disabled. If you previously used local storage, copy the files from
the old attachment directory or Compose volume into the root of the bucket, keeping each UUID filename as its object
key. This reconnects your existing attachment records to their files. Back up the bucket and Postgres together.

### Accounts and sign-in

Everything is under **Settings**, and everyone sees only the pages that their role allows. The first account has the role **Root**.

1. Start kam and open it within 30 minutes. A new kam needs no code: whoever makes the first account becomes Root. After
   that time setup is locked until kam starts again.
2. Enter your name, email address and a password. Then name your team, test email, make a project and invite people. Each of
   these can wait: a list on the start page, which only Root sees, keeps what is left.
3. Give a second person the role Root under **People**, so that nobody is locked out.

A kam that has accounts, but nobody who can sign in as Root, stays closed. It writes a setup code to its log at every
start, and `/setup` asks for the newest one.

`kam account reset EMAIL` on the server lets anyone who is locked out back in: it asks for a new password, or
takes it with `--password`, resets two-step sign-in, lets the account have a password and ends their sessions. It
finds only people, not machine, bot or system accounts. When the account may not have a password, it says so and asks
first; `--yes` agrees without asking. Password sign-in for everyone stays as it is: when it is off, the reset warns,
and `kam enable password-login` turns it on.

**People** adds accounts. A new person chooses a password through a link that works once, for three days. People sign in with their
username or email address. Changes in the settings are written to **History**.

#### Roles

A role is a set of permissions. Everyone has one role in kam. People also have a role in each project they are added to.

| Role | What it allows |
| --- | --- |
| Root | Everything (`*`), now and later. It cannot be changed or removed. Only Root has the name and logo, sign-in, backups and background work, unless you give those permissions to a role of your own |
| Admin | People, roles, external apps, integrations and machine accounts, AI, history, the wiki and every project |
| Member | Create projects, read and write the wiki, use Pilot, and the projects they are added to |
| Viewer | Read the wiki, use Pilot, and the projects they are added to |
| Project admin | Everything in one project. It cannot be changed or removed |
| Member, Viewer | In one project: work on items, or only read |

Under **Roles**, change the others or add your own. Permissions for projects can also be part of a role in kam, where they count in
every project. Nobody can give, change or take over a role or an account that can do more than they can. The last Root who can sign in
always stays. Someone who manages people can make a password link for an account, or email it to the person, so give that permission with care.
Manage sign-in and Manage backups are as strong as Root: a sign-in provider can give people any role, and a restore replaces the whole database.

#### When someone leaves

- **Deactivate** signs a person out and keeps them out. Their work stays, and you can hand their open items to someone else.
  **Activate** undoes it.
- **Delete** is for a deactivated account and cannot be undone. It removes the email address, ways to sign in, linked Slack and GitHub
  accounts, the inbox and Pilot chats. The name, username and everything they wrote stay. The address is free for a new account.
- **Remove the name** is for a deleted account. Their work and mentions then show “Former user”. A name that someone typed by hand
  stays. This cannot be undone either.

Only Root can do the last two, until you give that permission to another role. Backups keep what was in them.

#### Sign-in limits

Wrong passwords are limited for each account and address for 15 minutes. If kam runs behind a reverse proxy, set
`KAM_TRUSTED_PROXIES` to the proxy's addresses (such as `10.0.0.0/8`), or everyone seems to come from the proxy.

#### Health and background work

- `GET /api/health` answers 204 while kam reaches its database, and 503 when it does not. Use it to check that the server is up.
- `GET /api/ready` also answers 503 when no background work (notifications, email, webhooks, Slack, files) ran in the last
  three minutes on any kam process. Both say nothing more, since anyone may ask.
- Root sees how each kind of background work went under **Settings → Background work**: when it last ran and last went well,
  how many times in a row it failed, and the last error with what kam was doing. Addresses and secrets are taken out of errors.
- Set `KAM_LOG_FORMAT=json` to write the log as one JSON object a line, for a log collector.

#### New releases

kam never looks for a new release by itself. When Root opens kam and the last look is older than a week (a day after
a failed one), the side menu asks GitHub's public API for kam's list of releases; **Check now** asks again at once. It
sends no token and nothing about this server, and it never downloads or installs anything: it only tells. The answer
is kept in memory, so after a restart kam asks again the next time Root opens it. Root sees a dot after "Powered by
kam" in the side menu, green when a newer release exists and grey otherwise; it opens the running version, the newest
stable release with its date and a link to its page, when kam last looked, and why the last look failed if it did.
Only stable releases are suggested: drafts are skipped, and so is a release that GitHub marks as a pre-release or whose
version has a pre-release part, such as 0.5.0-beta.1. A build that is not a release is shown the newest stable
version but cannot be compared. Nobody else sees the dot. Set `KAM_RELEASE_CHECK=off` in the server's environment to
stop it: then kam asks nothing, the dot stays grey and the dialog hides **Check now**.

#### Backups and restore

Root sets backups up under **Settings → Backups**. Each part is optional and runs in the background without blocking anyone:

- **Database → S3**, every 12 hours by default. A backup is the whole database, as a ZIP
  [that you can open yourself](deploy.md#open-a-backup). It is not encrypted, so
  anyone who can read the storage can read items, comments and pages: keep the bucket private and turn on its server-side
  encryption. Saved keys and tokens in it stay locked with `KAM_SECRET_KEY`. Backups are kept for a number of days (14 by default) or by count (the newest N); the newest always stays.
- **Files → S3**, every 12 hours by default: new files in the file storage (`KAM_S3_*`) are copied to the backup storage,
  under `files/` when it shares the storage of database backups. Files that left the file storage stay in the backup as long
  as database backups are kept.
- Any S3-compatible storage works (AWS, MinIO, Cloudflare R2, Backblaze, SeaweedFS). The secret keys are stored
  sealed with `KAM_SECRET_KEY`. That key is not in the backup: keep it somewhere else. **Test** writes, reads, lists and
  removes a small file.
- When a backup fails, or none went well for a day past its schedule (for example because kam was off), Root gets a
  notice at the top of the inbox, an email once a day when email is set up, and the error under **Settings → Background work**.

**The key.** After a restore, the saved keys and tokens can be read only with the `KAM_SECRET_KEY` of the kam that made the
backup. The check says whether this server has it. If not, the restore stops, unless you choose to go on without them. Root then
finds the list of what to enter again in the inbox. [deploy.md](deploy.md#if-the-key-is-lost) says what else that means.

**Checks.** Before anything is replaced, kam reads the whole file and compares the ZIP's checksums, so a damaged or cut file
changes nothing. The checksums do not protect against someone who changes the file on purpose: whoever can write to the storage
can change what a restore brings back.

**Versions.** The check names the kam that made the backup, such as “with kam 0.2.0”. One you built yourself calls itself `dev`.
A backup can be restored by the version that made it and by newer ones, which bring its data up to date. An older kam
refuses it when the database has changed since. The database changes were started again on 25 December 2026, so a backup
made before that can't be restored: make a new one after updating.

**Restore.** On a new server, the setup page offers to restore instead of starting new, while setup is open. It asks for
the S3 settings and lists the database backups there. On a running kam, Root chooses a backup under Settings → Backups;
kam backs up the current data first. Both compare the backup with this server first, and name only what really differs:
a restore of the same server's data warns about nothing. A backup with database changes that this kam
doesn't know stops the restore, and the message names the version that made it. When the address
of kam is different, sign-in providers (which send people back to the old address) and passkeys (which belong to the old
host name) are turned off for now; so is two-step sign-in when Root gets codes by email and this server has no email.
They are kept, Root's password always works, and **Settings → Sign-in & 2FA** turns each on again once the address,
keys or email are right. Slack, GitHub and webhook addresses, email that stops, and files that the file storage here
does not have are only named. The restore runs in one transaction, so when anything fails the data that was there stays.
Files are not copied back: point `KAM_S3_*` at the storage that has them, such as the file backup.

For a backup too large for the browser, copy the file to the server, stop kam, and run `kam restore FILE`. It
prints the check, and changes nothing without `--yes`. `--turn-off providers,passkeys,two-step`
turns these off as well, on top of what the check turns off. `--without-saved-keys` goes on with another
`KAM_SECRET_KEY`. Start kam again afterwards.

**S3 permissions for backups.** The key given under Settings → Backups needs only these calls, inside the bucket and
folder it is given: write a file (`PutObject`), read one (`GetObject`), list the folder (`ListObjectsV2`, which IAM calls
`s3:ListBucket`) and remove one (`DeleteObject`). Database backups use all four: listing and reading to show and restore
them, removing for retention and for the file that **Test** writes. The file backup lists, writes and removes on the backup
side, and lists and reads on the file storage (`KAM_S3_*`), so that key needs `s3:ListBucket` too if it does not have it
already. kam never creates or configures buckets: create the bucket first. A smallest AWS policy, with `BUCKET` and
`FOLDER` replaced (one statement pair per bucket when files go to a separate one):

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ListTheFolder",
      "Effect": "Allow",
      "Action": "s3:ListBucket",
      "Resource": "arn:aws:s3:::BUCKET",
      "Condition": { "StringLike": { "s3:prefix": ["FOLDER/*"] } }
    },
    {
      "Sid": "FilesInTheFolder",
      "Effect": "Allow",
      "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
      "Resource": "arn:aws:s3:::BUCKET/FOLDER/*"
    }
  ]
}
```

With no folder, drop the `Condition` and use `arn:aws:s3:::BUCKET/*`. A bucket encrypted with a KMS key of your own also
needs `kms:GenerateDataKey` and `kms:Decrypt` on that key. With versioning on, removed backups stay as old versions until a
lifecycle rule expires them. Other S3-compatible stores:

- **MinIO, SeaweedFS:** the same policy JSON works (`mc admin policy create`); use path addressing.
- **Cloudflare R2:** an API token with *Object Read & Write* for the bucket; endpoint
  `https://ACCOUNT_ID.r2.cloudflarestorage.com`, region `auto`, path addressing.
- **Backblaze B2:** an application key limited to the bucket (and the folder as its name prefix) with `listFiles`,
  `readFiles`, `writeFiles` and `deleteFiles`; endpoint `https://s3.REGION.backblazeb2.com` and that region.

#### Two-step sign-in

People with a password can add one or more second steps under **Settings → Sign-in and security**, and choose which one kam asks for first. Root
chooses which of them exist, under **Sign-in & 2FA**:

- **Authenticator app:** a code from the phone. On at first.
- **Passkey:** fingerprint, face, PIN or a security key. Browsers allow it only when kam has a name with HTTPS as its address, or on
  `localhost`, and not with a number such as `127.0.0.1`.
- **Email:** a code to the address of the account, valid for 10 minutes. It needs [email](#email) on the server. When this is someone's
  second step, a link to reset the password by email also asks for a recovery code or a code from the app, because the mailbox alone
  would otherwise be enough.

Ten recovery codes help when everything else is lost. On the same page, Root can require a second step for everyone with a
password, and for Root itself. When a second step is switched off here, people who have only that one set up another
at their next sign-in. People who sign in through a provider are not asked, because that is the provider's job.

A change to the second steps asks for proof again: the password before the first one, and a second step after that.

Someone without any second step and recovery codes needs a person who manages people, who can **Reset two-step sign-in** on their account.
When nobody else can, as for the only Root, run `kam account reset EMAIL` on the server. The same helps when `KAM_SECRET_KEY` was lost, because codes from
apps can't be checked then.

#### Single sign-on

kam works with any OpenID Connect provider, and with several at once. Under **Sign-in & 2FA**:

1. Register kam at the provider as a confidential client with the authorization code flow and S256 PKCE. The return address is
   `<KAM_ORIGIN>/api/auth/oidc/callback`. Google and GitHub have their own: `/api/auth/google/callback` and
   `/api/auth/github/callback`. The form shows the right one.
2. Choose **Add provider** and enter its issuer address, client ID and secret. The issuer needs HTTPS, except on `localhost`.
   kam encrypts the secret and never shows it again. **Save and test** reads the provider's public settings.
3. Say where the roles are, if the provider should decide them: a path in the ID token, or in the user info when the ID token
   has no such field. Names with dots go in quotes, such as `resource_access."my.app".roles`.
4. Add rows to the role table: the exact value from the provider, and a role in kam. A row without a value is for everyone who signs
   in through this provider, so put it last. A provider cannot give Root.

The table is applied at every sign-in. The first row that matches counts. A role that the provider
gives cannot be changed by hand, and is removed at the next sign-in after the provider takes it away. Until then, or to act at
once, use **Deactivate** or **Sign out everywhere** under **People**. Without a match, the person cannot sign in. Without a table,
roles are set in kam.

**Create accounts** adds people who sign in for the first time. **Join accounts by email** connects a provider account to an
existing kam account with the same confirmed address. Whoever controls the provider can then sign in as those people, so it is
off at first.

**Google and GitHub** have their own entries under **Add provider**, with everything filled in that is the same for everyone:

| | Google | GitHub |
|---|---|---|
| Where to register kam | Google Cloud → Google Auth Platform → Clients, type **Web application** | Settings → Developer settings → **OAuth Apps**. This is not the GitHub App for repositories |
| Who gets in | Company domains, checked with what Google says about the account and not with the address | Organizations. An organization that restricts OAuth apps has to approve kam first |
| Values for the role table | A domain, such as `example.com` | An organization or a team, such as `acme` or `acme/support` |

Domains and organizations are optional. A **default role** with **Create accounts** and no domain or organization lets anyone
with such an account join, so the form warns about it.

**Roles** come from the role table of the provider, or from its default role for people who match no row. With **Sync roles**
on, they replace the role in kam at every sign-in. Off, they only give a first role. It is on for OpenID Connect and off for
Google and GitHub at first. A role can always be changed under People, and the page says when the next sign-in may replace it.

**Sync name** replaces the name in kam with the one from the provider at every sign-in. Off at first.

**Signing out** of kam or of the provider ends only that side, unless you set up more for OpenID Connect:

- **Sign out there too:** when someone who signed in with that provider clicks Sign out, kam asks whether to sign out of
  the provider as well (**Sign out of both**) or of kam only. With both, kam sends the provider the session's ID token,
  which it keeps sealed like the provider secrets, so the provider signs out without asking again. Add
  `https://<your kam>/login` as a post-logout redirect URI at the provider. kam asks only when the provider publishes
  a sign-out address (`end_session_endpoint`).
- **Back-channel logout:** enter the address the provider form shows (`/api/auth/oidc/logout/<provider id>`) as the
  back-channel logout URL at the provider, such as in a Keycloak client. Signing out there then ends the kam sessions that
  came from it.

Google and GitHub offer neither, so their kam sessions end on their own: after 4 days without use, or 30 days at most.
**Follow the provider's session** (OpenID Connect, on at first) ties each kam session to the provider's session. kam keeps
the provider's refresh token, sealed, and uses it when it renews its own sign-in, every 15 minutes while the page is open:

- If the person clicked, typed or scrolled since the last renewal, kam refreshes at the provider. Using kam keeps the
  provider's session alive, up to its maximum (in Keycloak, SSO Session Max, or the Remember Me maximum).
  The renewed ID token gives the role and name as a sign-in does (with Sync roles and Sync name), so a role changed at the
  provider counts within 15 minutes, and a person left without a role is signed out.
- If not, kam only asks the provider whether the session is still on (token introspection), which keeps nothing alive. A
  page left open on someone else's computer ends when the provider's idle time runs out (in Keycloak, SSO Session Idle).
- When the provider says the session is over, timed out or ended by someone, the kam session ends at that renewal.

Nothing is needed at the provider beyond refresh tokens, which Keycloak gives by default. Do not add the `offline_access`
scope: offline tokens outlive the provider's session. Sessions that began before it was switched on are not followed. With it
off, the provider's session times out on its own and kam stays signed in; the provider asks for the password at the next
sign-in through it.

**Required for** lists the roles that have to link a provider before they can use kam. Until then, kam shows them only a
page to link it, and they can't unlink it. Root is never held back, so a provider that is down can't lock everyone out.

**Passwords for accounts from a provider:** an account that a provider created signs in through its providers only. Under
People, **Allow a password** makes it local, so a password link works and the person can choose one under Sign-in and
security. **Providers only** does the opposite for an account with a linked provider that is on: the password stops working and
is removed.

**Linked providers:** each person sees theirs under Sign-in and security, with the account they use there. There they link more, unlink one as long as another way in
stays, and choose a password if their account came through a provider. People who manage accounts can unlink them under People,
or make a password link. GitHub is asked for the confirmed main
address, and for organizations and teams only when the settings use them. kam does not keep the token.

Checked with two other providers:

| | Keycloak 26.4 | Dex 2.45 |
|---|---|---|
| Issuer | `https://HOST/realms/REALM` | `https://HOST/dex` |
| Where the roles are | `realm_access.roles`. Add the realm role mapper to the ID token | `groups`, if the connector gives groups |
| Extra scope | none | `groups` |

#### Connected apps, machine accounts and bots

kam is its own OAuth server, with the authorization code flow and S256 PKCE and refresh tokens that change at every use. Clients find its addresses at `<KAM_ORIGIN>/.well-known/oauth-authorization-server`. There are three kinds:

- An **OAuth app** belongs to the person who adds it under **Settings → Linked Apps**, and only they can sign in with it. They
  need the permission **Create OAuth apps** (Admin has it), and Root can switch these apps off under **External Apps**. The owner ticks
  what the app may do, and can allow less when signing in. Nobody else sees the app or changes it. It never gets more than its owner has at that moment. Add it with its exact
  return addresses. An app on the person's own computer uses `http://127.0.0.1/PATH` and may use any port.
- A **machine account** is for scripts and other systems. It has its own name and one API key, and keeps working when the person
  who made it leaves. It cannot be assigned work. Under **Settings → Machine accounts** you tick what it may do, in the same
  grid as a role: **In kam** and **In every project**. The ticks are its own hidden role, so the key can do exactly that, in every
  project, without being added to any. You can only tick what you can do yourself, and it can never be Root. After you remove
  it, what it did stays and shows as a removed machine account.
- A **bot** is someone to talk to. Pilot is the only one now, and it comes with kam.

Each kind has its own look. People have a round picture with their letters. Machine accounts, bots and the system have a square one with
a sign, and a badge next to the name.

A machine account sends its key with each request:

```sh
curl -H "Authorization: Bearer $KAM_KEY" https://kam.example.org/api/v1/projects
```

The key looks like `kam_m_<id>_<secret>` and is shown once. It may have a last day, or never expire. **New key** stops the old
one at once, and **Remove key** leaves the account with no way in. Any key that is broken, unknown, expired or removed gets
"Invalid key". Machine accounts and connected apps reach projects, items, the wiki, files, search and the inbox. They never
reach settings, accounts or Pilot.

An app asks for access with its client ID and secret, and its access lasts 15 minutes. After that, it uses its refresh
token. A refresh token that is used twice ends the connection, because someone may have copied it. **New secret** leaves the old
one working for a day, so there is time to replace it.

AI tools that connect over MCP need no app. They describe themselves at their own web address (a client ID metadata document), and can
use only MCP. Nobody checks them first, so kam shows people where the tool comes from.

The web app uses the same tokens in cookies that scripts in a page cannot read. No other app can ask for that. One more cookie,
`kam_signed_in`, holds no secret: it tells the page that a session may be there, so a browser without one shows the sign-in at once. Serve kam and its API
from one address, such as `example.com` and `example.com/api`.

### Email

An admin sets email up under **Settings → Email**. kam uses it for invitations, sign-in codes, links to choose a new
password and notifications. Without it, people ask someone who manages people for such a link. The page shows the
last failure and sends a test message with each kind of settings.

| Field | Meaning |
|---|---|
| Send with | An SMTP server or Amazon SES |
| Sender address | The address mail comes from |
| Mail server | SMTP: host and port, such as `smtp.example.org:587` |
| User, Password | SMTP: set both, if the server asks for them |
| Encryption | SMTP: TLS (encrypted from the start), STARTTLS or None. Automatic means TLS on ports 465 and 2465, else STARTTLS. None only works without a password |
| Region, Access key, Secret key | SES: the region, such as `eu-west-1`, and the keys of a user that may only call `ses:SendEmail` |
| Session token, Endpoint | SES, optional: temporary keys and a private endpoint |

Passwords and keys are sealed with `KAM_SECRET_KEY` and never shown again; leave the field empty to keep the saved
one. With STARTTLS, kam sends nothing if the server does not offer encryption. If you use encryption from the start on
another port than 465, choose TLS.

**Separate settings for notifications.** Under **Separate settings for notifications**, notifications, digests and
reminders can go out with settings of their own, such as another sender or provider. Mail about the account itself
(invitations, sign-in codes, password links) always uses the account email settings, and so do notifications while
they have none of their own.

### Licences

kam is under the MIT licence. The licences of the software inside it are at `/licenses.txt` of every running kam.

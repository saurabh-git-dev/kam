# get_item

Read one work item: fields, description, links to other items, the newest comments and how many changes were made. list_comments and list_activities read the rest.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | yes | Work item key, such as ATL-42 |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get_item",
    "arguments": {
      "key": "ATL-42"
    }
  }
}
```

## Response

The item's key and title, then each field that has a value, its link, its description of up to 10,000 characters, and these sections when they have entries:

- **Linked work**: parent, sub-items, blocks, blocked by, implements, implemented by, related and duplicates, with title and status where the person can open the other item. "Duplicate link with" is the kind `duplicate`; "Duplicate of" is `duplicate_of`, and the other item shows it as "Has duplicate". Up to 25.
- **Files**: name, size, ID, and whether `read_file` reads it, shows it, gives an address to save it, or the file can be attached but not read, with the reason. Up to 25.
- **Linked issues and pull requests**, for `read_linked`, where the project lets AI read code. A line also says when the person has no account on a host, or a host did not answer.
- **Comments**: the newest 10, oldest first, each with its ID and the comment it answers. Each is cut at 2,000 characters.
- How many changes the history has, for `list_activities`.
- **Names you can use in suggestions**: the project's statuses, labels and members, when the agent may change this item.

```text
ATL-42: Fix the login loop
Status: In Progress
Priority: high
Assignees: Robin Diaz
Labels: bug, auth
Cycle: Sprint 14
Due date: 2026-12-30
Created: 2026-12-02
Link: https://kam.example.com/projects/ATL?item=7d0c…

Description:
After signing in, some users are sent back to the login page.

Linked work:
Parent ATL-40 (Sign-in rework, In Progress)
Blocked by OPS-7 (no access)

Files:
console.log · 14 KB · ID 3f2a… · read_file reads it
screen.png · 220 KB · ID 9b41… · read_file shows it

Linked issues and pull requests (read them with read_linked):
GitHub · pull request · Keep the session cookie · open · https://github.com/acme/web/pull/311

Comments, oldest first:
Comment 118, 2026-12-03 09:14 by Sam Lee: Seen on Safari only.
Comment 121, reply to comment 118, 2026-12-03 10:02 by Robin Diaz: Also on Firefox.

4 changes: list_activities reads them

Names you can use in suggestions:
Statuses: Backlog, Todo, In Progress, Done, Cancelled
Labels: bug, auth, ui
Members: Robin Diaz, Sam Lee
```

With more than 10 comments the heading reads `Comments. Newest 10 of 37, oldest first: …`. An item without comments says `No comments.`, so there is nothing for list_comments to read.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use a work item key such as ATL-42.` | `key` is not a key |

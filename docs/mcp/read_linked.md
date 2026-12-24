# read_linked

Read an issue, pull request or merge request that is linked to a work item, on GitHub, GitLab, Gitea or Forgejo: description, comments, reviews and changed code. Long ones come in parts. get_item gives the addresses.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

Only what is linked to the item can be read, with the person's own linked account on that host, and only where the project lets AI read code.

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `address` | string | yes | The address from get_item |
| `item` | string | yes | Key of the work item it is linked to, such as ATL-42 |
| `part` | integer |  | Which part to read. Defaults to 1 |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "read_linked",
    "arguments": {
      "item": "ATL-42",
      "address": "https://github.com/acme/web/pull/311"
    }
  }
}
```

## Response

The title and address, which part this is, then the state, author and branch, the description, the comments and reviews oldest first (each cut at 2,000 characters), the changed files with lines added and removed, and the diff of each file cut at 4,000 characters. Lock files and files that may hold keys have no diff. Likely credentials are left out. The whole comes in parts of 10,000 characters.

```text
Keep the session cookie
https://github.com/acme/web/pull/311
Part 1 of 1

State: open
By: robin-d
Branch: fix/login-loop

Description:
The cookie lost its SameSite setting …

Comments and reviews, oldest first:
2026-12-03 11:20 sam-lee on web/session.go: Should this be Lax?

Changed files (1):
web/session.go · modified · +3 -1

--- web/session.go
@@ -40,7 +40,9 @@
…
```

When the host has more than it gave, the text ends with `[GitHub has more files or comments than are shown here]`.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use the key of the work item that it is linked to, such as ATL-42.` | `item` is not a key |
| `This person has no linked account on GitHub.` | The person has not linked their account on that host |
| `GitHub could not be reached.` | The host did not answer |
| `This has N parts.` | `part` is out of range |

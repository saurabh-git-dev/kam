# list_comment_reactions

List the comments of a work item with their IDs and the emoji reactions to each, with who reacted.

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
    "name": "list_comment_reactions",
    "arguments": {
      "key": "ATL-42"
    }
  }
}
```

## Response

Every comment of the item, oldest first, with its ID and its first 200 characters, and under it one line for each emoji with the names of who reacted. With none, `This work item has no comments.`

```text
Comment 118, 2026-12-03 09:14 by Sam Lee: Seen on Safari only.
  👍 Robin Diaz, Kim Park
  👀 Robin Diaz
Comment 121, 2026-12-03 10:02 by Robin Diaz: Also on Firefox.
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use a work item key such as ATL-42.` | `key` is not a key |

# get_comment

Read one comment of a work item in full, with the rest of its thread. Use it when another tool shortened a comment.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `comment` | integer | yes | The comment ID, from list_comments or from where the comment was shortened |
| `key` | string | yes | Work item key, such as ATL-42 |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get_comment",
    "arguments": {
      "key": "ATL-42",
      "comment": 118
    }
  }
}
```

## Response

The comment's whole thread, in the form of `list_comments`, with every comment in full. A deleted comment reads `[This comment was deleted]`. When the thread is over 40,000 characters, only the comment that was asked for is in full and the others are cut at 2,000.

```text
Comment 118, 2026-12-03 09:14 by Sam Lee: Seen on Safari only.
  Comment 121, 2026-12-03 10:02 by Robin Diaz: Also on Firefox.
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `There is no comment with that ID on this work item. list_comments gives the IDs.` | The ID is not on this item |
| `Use a work item key such as ATL-42.` | `key` is not a key |

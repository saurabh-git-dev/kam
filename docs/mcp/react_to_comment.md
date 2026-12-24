# react_to_comment

Add an emoji reaction to a comment of a work item, or remove your own. It is saved at once, in the name of the connected person, and the comment's author is told. list_comment_reactions gives the comment IDs.

| | |
| --- | --- |
| Permission | `comments.write` |
| Changes work | yes, at once, in the name of the connected person |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `comment` | integer | yes | The comment ID from list_comment_reactions |
| `emoji` | string | yes | One emoji, such as 👍 |
| `key` | string | yes | Work item key, such as ATL-42 |
| `remove` | boolean |  | Remove the person's own reaction with this emoji instead |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "react_to_comment",
    "arguments": {
      "key": "ATL-42",
      "comment": 118,
      "emoji": "👍"
    }
  }
}
```

## Response

`Saved.` when the reaction was added, `Removed.` when `remove` took it away.

```text
Saved.
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Give one emoji, such as 👍.` | `emoji` is not one emoji |
| `There is no comment with that ID on this work item.` |  |
| `Use a work item key such as ATL-42.` | `key` is not a key |

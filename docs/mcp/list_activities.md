# list_activities

Read the history of a work item, newest first: who changed what and when, and who commented. Long histories come in pages.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | yes | Work item key, such as ATL-42 |
| `before` | integer |  | Read what came before this ID, from the last line of the previous call. Leave out for the newest |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_activities",
    "arguments": {
      "key": "ATL-42"
    }
  }
}
```

## Response

Up to 50 entries, newest first, each with its ID, time and who: a field changed from one value to another, a comment written, edited or deleted, the description added to or replaced, or the item created. A last line says how to read on. With none, `No history.`

```text
140 2026-12-20 16:41 Sam Lee changed state from "In Progress" to "Done"
131 2026-12-20 16:40 Sam Lee wrote comment 131
125 2026-12-05 08:00 Robin Diaz edited the description
101 2026-12-02 14:22 Robin Diaz created it as "Fix the login loop"
[Earlier history: call again with before 101]
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use a work item key such as ATL-42.` | `key` is not a key |

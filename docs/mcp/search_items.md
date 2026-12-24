# search_items

Search work items by words in the title, description or comments, or by key such as ATL-42.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `query` | string | yes | Words to look for, or a work item key |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "search_items",
    "arguments": {
      "query": "login loop"
    }
  }
}
```

## Response

Up to 25 work items, one a line: key, title, status, `archived` when it is, and the words around the match. `More items match. Use more specific words.` closes the list when there are more than 25, or more than 50 matches in all. With none, `No matching work items.`

```text
ATL-12 · Fix the login loop · In Progress · “users are sent back to the login page after…”
ATL-3 · Login page redesign · Done · archived
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use between 1 and 200 characters.` | `query` is empty, too long or has a null character |

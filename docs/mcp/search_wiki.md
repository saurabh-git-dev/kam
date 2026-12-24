# search_wiki

Search the workspace's wiki pages by words in the title or text. The wiki holds guides, decisions and notes that are not work items.

| | |
| --- | --- |
| Permission | `wiki.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `query` | string | yes | Words to look for |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "search_wiki",
    "arguments": {
      "query": "release checklist"
    }
  }
}
```

## Response

Up to 25 wiki pages, one a line: title, ID for `get_wiki_page`, and the words around the match. `[Showing 25 of N]` closes the list when there are more. With none, `No matching wiki pages.`

```text
Release checklist · ID 5c1d0e2a-… · “before tagging, run the release checklist in…”
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use between 1 and 200 characters.` | `query` is empty, too long or has a null character |

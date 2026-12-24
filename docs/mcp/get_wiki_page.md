# get_wiki_page

Read a wiki page. Long pages come in parts.

| | |
| --- | --- |
| Permission | `wiki.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | string | yes | The page ID from search_wiki |
| `part` | integer |  | Which part to read. Defaults to 1 |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "get_wiki_page",
    "arguments": {
      "id": "5c1d0e2a-7b3f-4e9a-8c6d-1f2e3a4b5c6d",
      "part": 1
    }
  }
}
```

## Response

The title, ID, when and by whom it was last edited, its link, which part this is when there are several, and the text in parts of 10,000 characters, with likely credentials left out.

```text
Wiki page: Release checklist
ID: 5c1d0e2a-7b3f-4e9a-8c6d-1f2e3a4b5c6d
Last edited: 2026-11-30 by Sam Lee
Link: https://kam.example.com/wiki?page=5c1d0e2a-…

1. Run the end-to-end tests.
…
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use a page ID from search_wiki.` | `id` is not a UUID |
| `This page has N parts.` | `part` is out of range |

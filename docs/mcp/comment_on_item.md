# comment_on_item

Add a comment to a work item. It is posted at once, in the name of the connected person, and people who follow the item are notified.

| | |
| --- | --- |
| Permission | `comments.write` |
| Changes work | yes, at once, in the name of the connected person |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `comment` | string | yes | The comment in Markdown. To mention a project member, who is then notified, write [@Full Name](person:ID) with the ID from list_members. For anyone else write the name without an @. Write #ATL-42 to link to another work item |
| `key` | string | yes | Work item key, such as ATL-42 |
| `files` | string[] |  | IDs of files to attach: one that upload_file led to, or one from get_item, which is attached as a copy. Only when the person asks for files |
| `reply_to` | integer |  | The ID of the comment to answer in its thread, from list_comments. Leave out for a new thread |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "comment_on_item",
    "arguments": {
      "key": "ATL-42",
      "comment": "Fixed in https://github.com/acme/web/pull/311. [@Sam Lee](person:8a2c…), can you check Safari?",
      "reply_to": 118
    }
  }
}
```

`files` needs `items.write` too. A comment has up to 10,000 characters.

## Response

`Saved.` and the item's key with its link.

```text
Saved.
ATL-42 · https://kam.example.com/projects/ATL?item=ATL-42
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Write a comment.` | `comment` is empty |
| `This connection may comment, but not attach files. …` | `files` without `items.write` |
| `The comment would be longer than 10000 characters.` |  |
| `… mentions no one: it isn't a member's full name. …` | An `@name` that is no member's full name |
| `You cannot change work in ATL. …` | The project does not let AI change work, or the person may only read there |

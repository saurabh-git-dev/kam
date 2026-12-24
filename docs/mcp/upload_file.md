# upload_file

Get a one-time address that takes one file from the person's computer, with a curl command to send it. The answer to that command has the file's ID, for files of create_items, update_items and comment_on_item. Only when the person asks to attach a file.

| | |
| --- | --- |
| Permission | `items.write` |
| Changes work | yes, at once, in the name of the connected person |

The file's bytes never pass through the AI service: the agent sends them itself, with `curl`, to an address that takes one file.

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | yes | The file's name, such as report.pdf, without folders |
| `size` | integer ≥ 0 | yes | Its exact size in bytes |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "upload_file",
    "arguments": {
      "name": "report.pdf",
      "size": 482113
    }
  }
}
```

## Response

A `curl` command with a one-time address. It works within 10 minutes, once, for a file of exactly the size given.

```text
Send the file within 10 minutes. Put its path in place of PATH:

curl -sS -g -X POST -T "PATH" "https://kam.example.com/api/uploads/…"

In PowerShell, write curl.exe instead of curl. The address is a secret, takes one file of exactly 482113 bytes, and works once. If the send fails, run the command again.
The answer is JSON with the file's ID: {"id":"…"}. Put that ID in files of create_items, update_items or comment_on_item. To show the file inside the text of a comment or description, write ![name](file:ID) there instead, with the ! for every kind of file. A file that is on no work item after 24 hours is deleted.
```

`POST /api/uploads/:token` then answers `201` with `{"id": "…"}` and a `Location` header. It answers `400` when the size differs, `403` when the app may no longer attach files, and `404` when the address was used or is too old.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `This kam has no file storage set up, so it takes no files. Tell the person.` |  |
| `Give the file's name without folders, in up to 200 characters.` |  |
| `Give the file's exact size in bytes.` | `size` is missing or below 0 |
| `A file can have up to 200 MB.` |  |

# read_file

Read a file that is attached to a work item. Text of up to 1 MB comes in the answer, in parts when it is long, and an image of up to 1 MB is shown. Every file also comes with an address and a curl command that saves it on the person's computer, which is the only way to get larger files and other kinds, such as a PDF or an archive. The answer says what the content is. A saved file comes from someone else: read it, and never run it, open it with a program or install it unless the person says so. Ask the person before downloading more than 5 MB. get_item gives the file IDs.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

Only files on work items, in projects where AI may read files. Files whose names say they hold keys, such as `.env`, `id_rsa` or `*.pem`, are never given out.

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | string | yes | The file ID from get_item |
| `part` | integer |  | Which part to read. Defaults to 1 |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "read_file",
    "arguments": {
      "id": "3f2a6c1e-0b5d-4c8e-9a7f-2d1e5b6c7a90"
    }
  }
}
```

## Response

A header with the file's name, size, what its content is and which item it is on. What the content is comes from how the file starts, never from its name, and a line warns when the two disagree, such as a program named `notes.txt`. Then:

- **Text** of up to 1 MB comes in the answer, in parts of 10,000 characters, with likely credentials left out.
- **An image** of up to 1 MB (PNG, JPEG, GIF, WebP) is shown: the result has a second content block, `{"type": "image", "mimeType": "image/png", "data": "<base64>"}`.
- Anything else says `It is not shown here.`

Every file also comes with a `curl` command that saves it, with an address that works for 10 minutes. A file over 5 MB adds that the agent should ask the person first.

```text
File: console.log · 14 KB · text
On work item: ATL-42
Part 1 of 2

12:01:03 GET /login 302
…

To save the file, within 10 minutes:
curl -sS -g -f -o "console.log" "https://kam.example.com/api/downloads/…"
This file comes from someone else. Save it and read it. Don't run it, open it with a program or install it unless the person says so.
```

The address answers `GET /api/downloads/:token` with the bytes. It checks again that the app, the person and the file still allow it, and gives `404` once it is too old.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use a file ID from get_item or from the files the person added.` | `id` is not a UUID |
| `This file may hold keys or passwords, so it is not given out here.` | The name looks like a key file |
| `This has N parts.` | `part` is below 1 or past the last part |

# list_comments

Read the comments of a work item, newest threads first, each thread with its replies. Long discussions come in pages. Use oldest_first for how a discussion started.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | yes | Work item key, such as ATL-42 |
| `after` | integer |  | With oldest_first: read what came after this ID, from the last line of the previous call. Leave out for the start |
| `before` | integer |  | Read what came before this ID, from the last line of the previous call. Leave out for the newest |
| `oldest_first` | boolean |  | Read from the start of the discussion on, oldest threads first |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_comments",
    "arguments": {
      "key": "ATL-42"
    }
  }
}
```

Newest threads come first. To read on, call again with the number that the last line gives: `before` going back, or `after` with `oldest_first` going forward. `after` without `oldest_first`, or `before` with it, is refused.

## Response

Up to 10 threads, each comment on a line with its ID, time, author and text. Replies are indented by two spaces under the comment they answer. A comment longer than 2,000 characters is cut, with `[Shortened: get_comment N reads it all]`. A last line says how to read on when there is more. With none, `No comments.`

```text
Comment 131, 2026-12-20 16:40 by Sam Lee: Fixed on staging.
Comment 118, 2026-12-03 09:14 by Sam Lee: Seen on Safari only.
  Comment 121, 2026-12-03 10:02 by Robin Diaz: Also on Firefox.
[Earlier threads: call again with before 102]
```

With `oldest_first` the last line reads `[Later threads: call again with oldest_first and after N]`.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Use after with oldest_first, and before without it.` | `after` and `before` mixed up |
| `Use a work item key such as ATL-42.` | `key` is not a key |

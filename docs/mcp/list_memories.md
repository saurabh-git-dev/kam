# list_memories

List what Pilot, the AI of this system, remembers for the connected person, most recently used first, or what matches words.

| | |
| --- | --- |
| Permission | `memories.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `query` | string |  | Words to look for. Leave out for the most recently used |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_memories",
    "arguments": {
      "query": "release notes"
    }
  }
}
```

## Response

Up to 50 memories, one a line: the ID, the text, and the work item or projects it is about. A memory about a project the
person can no longer read is left out.

```text
- 5d0b6a4e-2f8c-4d47-9a3e-1c7f0b2d9e61 · Write release notes in British English · about ATL
```

`Pilot remembers nothing that matches.` when there is none.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Memory is turned off for this person.` | The team or the person turned memory off, or their role does not let Pilot remember |
| `Use up to 200 characters.` | `query` is longer |

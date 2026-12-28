# save_memory

Have Pilot remember something for the connected person, only when they ask for it. It is saved at once.

| | |
| --- | --- |
| Permission | `memories.write` |
| Changes work | yes, at once: the person's own memories |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `text` | string | yes | What to remember, up to 500 characters |
| `item` | string |  | Key of the work item it is about, such as ATL-42 |
| `project` | string |  | Key of the project it is about, when it is not about one item |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "save_memory",
    "arguments": {
      "text": "Write release notes in British English",
      "project": "ATL"
    }
  }
}
```

## Response

The new memory's ID. Past the team's limit (200 unless an admin changed it), the least recently used memories go. An
item or project the person cannot read is left out of the memory.

```text
Remembered, as 5d0b6a4e-2f8c-4d47-9a3e-1c7f0b2d9e61. The person can undo it: forget_memory, or their Memory page.
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Memory is turned off for this person.` | The team or the person turned memory off, or their role does not let Pilot remember |
| `Write the memory in 1 to 500 characters.` | `text` is empty or longer |

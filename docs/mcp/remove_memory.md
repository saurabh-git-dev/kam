# remove_memory

Have Pilot forget something it remembers for the connected person, only when they ask for it.

| | |
| --- | --- |
| Permission | `memories.write` |
| Changes work | yes, at once: the person's own memories. It cannot be undone |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `id` | string | yes | The memory ID from list_memories |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "remove_memory",
    "arguments": {
      "id": "5d0b6a4e-2f8c-4d47-9a3e-1c7f0b2d9e61"
    }
  }
}
```

## Response

What was forgotten.

```text
Forgotten: “Write release notes in British English”.
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Memory is turned off for this person.` | The team or the person turned memory off, or their role does not let Pilot remember |
| `Not found, or not available to this person.` | The person has no memory with that ID |

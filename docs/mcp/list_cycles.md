# list_cycles

List a project's cycles with their dates, and which one is running now, which come next and which have ended.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `project` | string | yes | Project key, such as ATL |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_cycles",
    "arguments": {
      "project": "ATL"
    }
  }
}
```

## Response

The project's cycles, oldest first, with their dates and whether each has ended, is running now or is upcoming. The first line gives today's date in the person's own time zone, which decides that. With none, `Project ATL has no cycles.`

```text
Cycles of ATL, oldest first. Today is 2026-12-24 (Europe/Berlin).
Sprint 13 · 2026-12-01 to 2026-12-14 · ended
Sprint 14 · 2026-12-15 to 2026-12-28 · running now
Sprint 15 · 2026-12-29 to 2027-01-11 · upcoming
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

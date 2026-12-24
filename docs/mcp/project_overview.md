# project_overview

Counts by status for a project, with overdue, blocked and unassigned work and status changes from the last 7 days.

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
    "name": "project_overview",
    "arguments": {
      "project": "ATL"
    }
  }
}
```

## Response

The project's counts by status and for the last 7 days, then five lists in the form of `list_items`, each with its total: overdue, blocked, in progress, due in the next 7 days, and open and unassigned. Last come the status changes of the last 7 days, newest first, up to 40.

```text
Project Atlas (ATL)
Open: 31. Backlog: 12. To do: 11. In progress: 8. Completed: 140. Cancelled: 6.
Last 7 days: 5 created, 9 completed.

Overdue (1):
ATL-12 · Fix the login loop · In Progress · high · due 2026-12-20 · Robin Diaz

Blocked (0):
None.

In progress (8):
…

Due in the next 7 days (2):
…

Open and unassigned (4):
…

Status changes in the last 7 days, newest first (up to 40):
2026-12-23 Sam Lee moved ATL-31 (Rate limits) to Done
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

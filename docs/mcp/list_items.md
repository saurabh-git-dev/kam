# list_items

List work items by status, due date, blockers or assignment. Use this for questions such as what is overdue, blocked or unassigned.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `assignee` | string |  | Only items assigned to this person: the ID, or the whole name as it appears |
| `blocked` | boolean |  | Only blocked items |
| `cycle` | string |  | Only items in the cycle with this name, from list_cycles, or current for the cycle running now |
| `due` | `any` \| `overdue` \| `next_7_days` |  | Defaults to any |
| `mine` | boolean |  | Only items assigned to the person asking |
| `module` | string |  | Only items in the module with this name, from list_modules |
| `project` | string |  | Project key, such as ATL. Leave out for every available project |
| `status` | `open` \| `backlog` \| `unstarted` \| `started` \| `completed` \| `cancelled` \| `any` |  | Defaults to open, which is everything not completed or cancelled |
| `unassigned` | boolean |  | Only items without an assignee |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_items",
    "arguments": {
      "project": "ATL",
      "status": "open",
      "due": "overdue"
    }
  }
}
```

All filters are combined. Without `project`, every project the agent can see is searched.

## Response

Up to 25 work items, one a line: key, title, status, priority unless it is none, due date if there is one, and the assignees or `unassigned`. `[Showing 25 of N]` closes the list when there are more. With none, `None.`

```text
ATL-12 · Fix the login loop · In Progress · high · due 2026-12-20 · Robin Diaz
ATL-19 · Update the privacy page · Todo · due 2026-12-22 · unassigned
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

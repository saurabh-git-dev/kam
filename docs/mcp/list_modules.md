# list_modules

List a project's modules, with how many of their items are open and completed.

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
    "name": "list_modules",
    "arguments": {
      "project": "ATL"
    }
  }
}
```

## Response

The project's modules, with how many of their items are open and completed. With none, `Project ATL has no modules.`

```text
Modules of ATL:
Sign-in · 6 open · 21 completed
Billing · 3 open · 8 completed
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

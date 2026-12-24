# list_projects

List the projects that are available, with their keys and names.

| | |
| --- | --- |
| Permission | `project.read` |
| Changes work | no |

## Request

No arguments.

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_projects",
    "arguments": {}
  }
}
```

## Response

One line for each project the agent can see: its key and name. With none, `No projects are available.`

```text
ATL · Atlas
OPS · Operations
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

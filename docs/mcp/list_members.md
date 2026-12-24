# list_members

List the members of a project with their IDs. They are the people who can be assigned and mentioned there. Use it before you assign or mention someone.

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
    "name": "list_members",
    "arguments": {
      "project": "ATL"
    }
  }
}
```

## Response

The project's members, with the IDs that assignees and mentions take. With none, `Project ATL has no members.`

```text
Members of ATL:
Robin Diaz · ID 0f6b…
Sam Lee · ID 8a2c…
```

A mention in a description or comment is written `[@Robin Diaz](person:0f6b…)`.

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

None of its own.

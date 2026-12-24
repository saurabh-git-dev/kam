# move_item

Move a work item to another project, where it gets a new key; the old key still leads to it. It is saved at once, in the name of the connected person, who needs the right to change work in both projects. Its sub-items move along, comments, history and files stay with it. Its own parent stays behind, so it has none there.

| | |
| --- | --- |
| Permission | `items.write` |
| Changes work | yes, at once, in the name of the connected person. It overwrites what is there (`destructiveHint`) |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `key` | string | yes | Work item key, such as ATL-42 |
| `project` | string | yes | Key of the project to move it to |
| `assignees` | string[] |  | Names of people there. Leave out to keep the current ones who can see that project |
| `cycle` | string |  | Name of a cycle there |
| `labels` | string[] |  | Names of labels there. Leave out for those of the same name |
| `leave_sub_items` | boolean |  | Keep its sub-items where they are, without this parent. They move along unless asked |
| `module` | string |  | Name of a module there |
| `skip_relations` | boolean |  | Drop its links to other work. They are kept unless asked |
| `status` | string |  | Name of a status there. Leave out for the one of the same name or group |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "move_item",
    "arguments": {
      "key": "ATL-42",
      "project": "OPS",
      "status": "Todo",
      "labels": [
        "bug"
      ]
    }
  }
}
```

Left out, the status is the one of the same name or group there, labels are those of the same name, and assignees stay where they can see the new project.

## Response

`Saved.` and the item's new key with its link.

```text
Saved.
OPS-18 · https://kam.example.com/projects/OPS?item=OPS-18
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `The work item is in OPS already.` |  |
| `Name a status of OPS.` | No status fits, or `status` is not one there |
| `Some of these are not a label in OPS: …` | Also for assignees, a cycle or a module |
| `You cannot change work in OPS. …` | The person may not change work in one of the two projects |
| `This work item is archived, so it cannot be changed.` |  |

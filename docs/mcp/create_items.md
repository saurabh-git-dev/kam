# create_items

Create work items in a project. They are saved at once, in the name of the connected person. Search first, so that nothing is created twice.

| | |
| --- | --- |
| Permission | `items.write` |
| Changes work | yes, at once, in the name of the connected person |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `items` | object[] | yes | Up to 20 new work items |
| `items[].title` | string | yes | Short and specific, without the project key |
| `items[].assignees` | string[] |  | IDs of project members, from list_members. A full name also works when only one member has it |
| `items[].cycle` | string |  | Name of a cycle |
| `items[].description` | string |  | Markdown. To mention a project member, who is then notified, write [@Full Name](person:ID) with the ID from list_members. For anyone else write the name without an @. Write #ATL-42 to link to another work item |
| `items[].due_date` | string |  | YYYY-MM-DD |
| `items[].files` | string[] |  | IDs of files to attach: one that upload_file led to, or one from get_item, which is attached as a copy. Only when the person asks for files |
| `items[].labels` | string[] |  | Names of labels that exist in the project |
| `items[].module` | string |  | Name of a module |
| `items[].parent` | string |  | Key of an existing work item in the same project that this is a part of |
| `items[].priority` | `none` \| `low` \| `medium` \| `high` \| `urgent` |  | Defaults to none |
| `items[].relations` | object[] |  | Relations to other work items, also of other projects. For the Nth new work item of this list give "item N" as the key, on the later one of the two |
| `items[].relations[].key` | string | yes | Key of the other work item, such as ATL-43 |
| `items[].relations[].kind` | `blocks` \| `blocked_by` \| `implements` \| `implemented_by` \| `related` \| `duplicate` | yes | How this work item relates to the other one |
| `items[].start_date` | string |  | YYYY-MM-DD |
| `items[].status` | string |  | Name of a status. Leave out for the project's first one |
| `project` | string | yes | Project key, such as ATL |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "create_items",
    "arguments": {
      "project": "ATL",
      "items": [
        {
          "title": "Fix the login loop",
          "description": "Seen by [@Sam Lee](person:8a2c…). Follows #ATL-40.",
          "priority": "high",
          "assignees": [
            "0f6b…"
          ],
          "labels": [
            "bug"
          ],
          "due_date": "2026-12-30"
        },
        {
          "title": "Test the login on Safari",
          "relations": [
            {
              "kind": "blocked_by",
              "key": "item 1"
            }
          ]
        }
      ]
    }
  }
}
```

Statuses, labels, modules and cycles are named as `get_item` lists them, case aside. An item without `status` gets the project's first one. A title has up to 250 characters and a description up to 10,000. All items are saved together, or none.

## Response

`Saved.` and the key of each new item with its link.

```text
Saved.
ATL-43 · https://kam.example.com/projects/ATL?item=ATL-43
ATL-44 · https://kam.example.com/projects/ATL?item=ATL-44
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Suggest between 1 and 20 work items at a time.` | `items` is empty or too long |
| `You cannot change work in ATL. …` | The person may only read there, or the project does not let AI change work |
| `A title needs between 1 and 250 characters.` |  |
| `The description would be longer than 10000 characters.` |  |
| `Write dates as YYYY-MM-DD.` |  |
| `The due date can't be before the start date.` |  |
| `No status in ATL is called "Doing". Use one of these or leave it out: …` | A name that the project does not have, for a status, label, module, cycle or member |
| `More than one member of ATL is called "Sam Lee". …` | A name that fits several members; give the ID |
| `The parent must be in the same project.` |  |
| `Use one of these kinds of relation: …` |  |
| `"item 3" is not an earlier work item of this list. …` | A relation to a later item, or to the item itself |
| `Attach at most 10 files to one work item at a time.` |  |
| `… mentions no one: it isn't a member's full name. …` | An `@name` in the description that is no member's full name |
| `Item 2: …` | With several items, any of these names the item it is about |

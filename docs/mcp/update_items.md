# update_items

Change existing work items: title, description, status, priority, people, labels, module, cycle, dates, parent, relations and files to add. The changes are saved at once, in the name of the connected person. Read an item first, and give only the fields that should change. Nothing is saved when one of the changes is not possible.

| | |
| --- | --- |
| Permission | `items.write` |
| Changes work | yes, at once, in the name of the connected person. It overwrites what is there (`destructiveHint`) |

## Request

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `changes` | object[] | yes | Up to 20 work items, each once |
| `changes[].key` | string | yes | Work item key, such as ATL-42 |
| `changes[].add_assignees` | string[] |  | IDs of project members, from list_members. A full name also works when only one member has it |
| `changes[].add_labels` | string[] |  | Names of labels that exist in the project |
| `changes[].add_relations` | object[] |  | Relations to add. For a part of a larger work item use parent instead. duplicate only links the two, both ways, and also across projects. duplicate_of says that this work item is the duplicate: it links it to the other one of the same project, adds the Duplicate label and sets a cancelled status, so give no status with it |
| `changes[].add_relations[].key` | string | yes | Key of the other work item, such as ATL-43 |
| `changes[].add_relations[].kind` | `blocks` \| `blocked_by` \| `implements` \| `implemented_by` \| `related` \| `duplicate` \| `duplicate_of` | yes | How this work item relates to the other one |
| `changes[].add_to_description` | string |  | Markdown to add below the current description. Prefer this to a new description. To mention a project member, who is then notified, write [@Full Name](person:ID) with the ID from list_members. For anyone else write the name without an @. Write #ATL-42 to link to another work item |
| `changes[].cycle` | string |  | Name of a cycle, or empty to clear it |
| `changes[].description` | string |  | Markdown that replaces the whole description. To mention a project member, who is then notified, write [@Full Name](person:ID) with the ID from list_members. For anyone else write the name without an @. Write #ATL-42 to link to another work item |
| `changes[].due_date` | string |  | YYYY-MM-DD, or empty to clear it |
| `changes[].files` | string[] |  | IDs of files to attach: one that upload_file led to, or one from get_item, which is attached as a copy. Only when the person asks for files |
| `changes[].module` | string |  | Name of a module, or empty to clear it |
| `changes[].parent` | string |  | Key of the work item in the same project that this is a part of, or empty for no parent. It replaces the current parent |
| `changes[].priority` | `none` \| `low` \| `medium` \| `high` \| `urgent` |  | A new priority |
| `changes[].remove_assignees` | string[] |  | IDs of project members, from list_members. A full name also works when only one member has it |
| `changes[].remove_labels` | string[] |  | Names of current labels |
| `changes[].remove_relations` | object[] |  | Relations to remove, as get_item shows them. duplicate also removes a link to a duplicate of this one |
| `changes[].remove_relations[].key` | string | yes | Key of the other work item, such as ATL-43 |
| `changes[].remove_relations[].kind` | `blocks` \| `blocked_by` \| `implements` \| `implemented_by` \| `related` \| `duplicate` \| `duplicate_of` | yes | How this work item relates to the other one |
| `changes[].start_date` | string |  | YYYY-MM-DD, or empty to clear it |
| `changes[].status` | string |  | Name of a status |
| `changes[].title` | string |  | A new title |

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "update_items",
    "arguments": {
      "changes": [
        {
          "key": "ATL-42",
          "status": "Done",
          "add_labels": [
            "verified"
          ],
          "add_relations": [
            {
              "kind": "blocks",
              "key": "ATL-50"
            }
          ]
        }
      ]
    }
  }
}
```

Give only what should change. A field that already has the value is left alone. An empty `module`, `cycle`, `start_date`, `due_date` or `parent` clears it. `description` replaces the whole text and is refused when the old text has mentions, links or files that the new one drops; `add_to_description` adds below it instead. All changes are saved together, or none.

## Response

`Saved.` and the key of each changed item with its link. Items that already had every value are named on a last line.

```text
Saved.
ATL-42 · https://kam.example.com/projects/ATL?item=ATL-42
Already like this, so not changed: ATL-44
```

## Errors

The result has `isError: true` and one of these texts, besides the ones that [every tool](README.md#errors) can give.

| Text | When |
| --- | --- |
| `Suggest changes to between 1 and 20 work items at a time.` | `changes` is empty or too long |
| `Put all changes to one work item in one entry.` | One item twice |
| `Use either description or add_to_description.` |  |
| `This description mentions people or work items, has files, or was not shown to you in full. …` | `description` would drop a mention, a link or a file, or the old text was cut when it was read |
| `This work item is archived, so it cannot be changed.` |  |
| `Nothing would change. The work already has these values.` |  |
| `Use one of these kinds of relation: …` |  |
| `It has no relation "blocks" with ATL-50. get_item shows its relations.` | A relation to remove that is not there |
| `The duplicate link with ATL-50 stays while one of the two is cancelled as a duplicate. Give that one another status first.` |  |
| `duplicate_of sets the status itself. Leave status out.` |  |
| `Give duplicate_of alone, without another duplicate relation of the same work item.` |  |
| `ATL-42 and OPS-7 are in different projects. …` | `duplicate_of` across projects |
| `ATL-50 is itself closed as a duplicate of ATL-51.` | Name the original instead |
| `ATL-60 is closed as a duplicate of ATL-42, so ATL-42 can't be a duplicate itself.` |  |
| `ATL-42 is already a duplicate of ATL-51. Remove that link first.` |  |
| `A work item can't relate to itself.` |  |
| `The parent must be in the same project. A relation can link to another project.` |  |
| `ATL-42: …` | With several items, any refusal of `create_items` names the item it is about |

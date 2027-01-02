import { Menu, toast, type MenuEntry } from "@kam/ui"
import { Archive, Copy, Link2, PanelRight, SquareCheck } from "@kam/ui/icons"
import { PriorityIcon, WorkflowIcon } from "@kam/ui/workflow"
import { useEffect } from "react"
import { useBoard } from "../../hooks/useBoard"
import { useBulkChange } from "../../hooks/useBulkChange"

const priorities = ["urgent", "high", "medium", "low", "none"]
const priorityName = (value: string) =>
    value === "none" ? "No priority" : value[0].toUpperCase() + value.slice(1)

function copy(text: string, what: string) {
    navigator.clipboard.writeText(text).then(
        () => toast({ title: what + " copied" }),
        (error: Error) =>
            toast.error({
                title: "Could not copy the " + what.toLowerCase(),
                description: error.message,
            }),
    )
}

/**
 * The one menu of an item on the board, the list and the table: opened with "." on the focused one or a right-click.
 * It acts on the whole selection when the item is part of it.
 */
export function ItemMenu() {
    const page = useBoard()
    const { itemMenu, data, selection, projectKey, openItem, pick } = page
    const id = itemMenu.target?.id
    const targets = id && selection?.has(id) ? selection : new Set(id ? [id] : [])
    const bulk = useBulkChange({ ...page, selection: targets })
    const { undo, runUndo } = bulk
    useEffect(() => {
        if (undo) toast({ title: undo.text, action: { label: "Undo", onAction: runUndo } })
        // A new change is news; runUndo follows it.
        // oxlint-disable-next-line react-hooks/exhaustive-deps
    }, [undo])
    const item = data.items.find((one) => one.id === id)
    if (!itemMenu.target || !item) return null
    const key = projectKey + "-" + item.number
    const several = targets.size > 1
    const everyone = bulk.selected
    const edits: MenuEntry[] = data.canEdit
        ? [
              {
                  value: "status",
                  label: "Status",
                  items: data.states.map((state) => ({
                      value: state.id,
                      label: state.name,
                      icon: <WorkflowIcon icon={state.icon} color={state.color} size={16} />,
                      selected: !several && item.stateId === state.id,
                      onSelect: () => bulk.status(state.id),
                  })),
              },
              {
                  value: "priority",
                  label: "Priority",
                  items: priorities.map((value) => ({
                      value,
                      label: priorityName(value),
                      icon: <PriorityIcon value={value} size={16} label={priorityName(value)} />,
                      selected: !several && item.priority === value,
                      onSelect: () => bulk.priority(value),
                  })),
              },
              {
                  value: "assignees",
                  label: "Assignees",
                  multiple: true,
                  items: data.people
                      .filter((one) => !one.bot && one.assignable)
                      .map((person) => ({
                          value: person.id,
                          label: person.name,
                          selected: everyone.every((one) => one.assigneeIds.includes(person.id)),
                          onSelect: () => bulk.assignee(person.id),
                      })),
              },
              {
                  value: "labels",
                  label: "Labels",
                  multiple: true,
                  items: data.labels.map((label) => ({
                      value: label.id,
                      label: label.name,
                      selected: everyone.every((one) => one.labelIds.includes(label.id)),
                      onSelect: () => bulk.label(label.id),
                  })),
              },
          ]
        : []
    const items: MenuEntry[] = [
        ...(several
            ? []
            : [
                  {
                      value: "open",
                      label: "Open",
                      icon: <PanelRight />,
                      shortcut: "Enter",
                      onSelect: () => openItem(item.id),
                  },
              ]),
        ...edits,
        ...(data.canEdit && !several
            ? [
                  {
                      value: "select",
                      label: selection?.has(item.id) ? "Leave the selection" : "Select",
                      icon: <SquareCheck />,
                      onSelect: () => pick(item.id),
                  },
              ]
            : []),
        { value: "copy-key", label: "Copy key", icon: <Copy />, onSelect: () => copy(key, "Key") },
        {
            value: "copy-link",
            label: "Copy link",
            icon: <Link2 />,
            onSelect: () =>
                copy(
                    location.origin +
                        "/projects/" +
                        encodeURIComponent(projectKey) +
                        "?item=" +
                        key,
                    "Link",
                ),
        },
        ...(data.canEdit
            ? [
                  {
                      value: "archive",
                      label: item.archivedAt ? "Restore" : "Archive",
                      icon: <Archive />,
                      danger: !item.archivedAt,
                      onSelect: () => bulk.archive(!item.archivedAt),
                  },
              ]
            : []),
    ]
    return (
        <Menu
            label={several ? targets.size + " items" : key}
            items={items}
            anchor={itemMenu.target.anchor}
            open
            onOpenChange={(open) => !open && itemMenu.close()}
        />
    )
}

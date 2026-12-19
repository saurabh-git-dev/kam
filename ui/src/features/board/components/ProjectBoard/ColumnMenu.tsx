import { Button } from "@kam/ui"
import { MoreHorizontal } from "@kam/ui/icons"
import {
    sortNames,
    type Column,
    type ColumnSort,
    type ViewColumn,
} from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoardContext"
import { ActionMenu, type MenuEntry } from "./ActionMenu"
import { startColumns, useColumnEditor } from "./ColumnEditor"

const sorts: [ColumnSort, string, string?][] = [
    ["manual", "Manual", "drag"],
    ["status", "Status"],
    ["priority", "Priority"],
    ["due", "Due date"],
    ["created", sortNames.created],
    ["oldest", sortNames.oldest],
    ["updated", sortNames.updated],
    ["title", sortNames.title],
]

/**
 * A column's menu beside its +, like a list's menu in Trello: its own sort, kept in the view, then adding to its
 * other statuses, selecting its items, editing and hiding it. A sheet from the bottom on phones.
 */
export function ColumnMenu({ column }: { column: Column }) {
    const { display, data, arrange, openCreate, setSelection } = useBoard()
    const editor = useColumnEditor()
    if (!column.states) return null
    const several = column.states.length > 1
    // The view's columns, made from its statuses when it had none of its own, so a sort has a place to stay.
    const change = (each: (one: ViewColumn) => ViewColumn) =>
        arrange({ group: "state", columns: startColumns(display, data.states).map(each) })
    const own = (part: Partial<ViewColumn>) =>
        change((one) => (one.id === column.id ? { ...one, ...part } : one))
    const current = column.viewColumn?.sort ?? (display.columns?.length ? undefined : column.sort)
    const entries: MenuEntry[] = [
        { heading: "Sort this column" },
        ...sorts
            .filter(([sort]) => sort !== "status" || several)
            .map(([sort, label, hint]) => ({
                label,
                hint,
                checked: (current ?? display.sort) === sort,
                run: () => own({ sort }),
            })),
        "-",
        {
            label: "Use for all columns",
            run: () =>
                change((one) => ({
                    ...one,
                    sort: current === "status" && one.states.length < 2 ? undefined : current,
                })),
        },
        { label: "Back to default", run: () => change((one) => ({ ...one, sort: undefined })) },
        "-",
        ...(data.canEdit
            ? column.states.slice(1).map((state) => ({
                  label: "Add to " + state.name,
                  run: () => openCreate(state.id),
              }))
            : []),
        ...(data.canEdit && column.items.length
            ? [
                  {
                      label: "Select all in column",
                      run: () => setSelection(new Set(column.items.map((item) => item.id))),
                  },
              ]
            : []),
        { label: "Edit column", run: editor.open },
        { label: "Hide column", run: () => own({ hidden: true }) },
    ]
    return (
        <>
            <ActionMenu
                title={column.name}
                entries={entries}
                trigger={
                    <Button variant="ghost" size="icon-sm" aria-label={"Menu of " + column.name}>
                        <MoreHorizontal size={15} />
                    </Button>
                }
            />
            {editor.dialog}
        </>
    )
}

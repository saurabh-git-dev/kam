import { Button, Checkbox } from "@kam/ui"
import { ArrowRight, Columns3 } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { ReactNode } from "react"
import type { State, ViewColumn } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { leftOut, ownColumn, startColumns, useColumnEditor } from "./ColumnEditor"

function Toggle({
    checked,
    toggle,
    children,
}: {
    checked: boolean
    toggle: () => void
    children: ReactNode
}) {
    return (
        <label className="flex min-w-0 items-center gap-2 text-sm">
            <Checkbox checked={checked} onCheckedChange={toggle} />
            {children}
        </label>
    )
}

/** A column's statuses, with an arrow at the one a card dropped into it gets. */
function Statuses({ column, states }: { column: ViewColumn; states: State[] }) {
    const members = column.states.flatMap((id) => states.find((state) => state.id === id) ?? [])
    return (
        <span className="flex min-w-0 items-center gap-1 text-ink-faint">
            {members.map((state) => (
                <span key={state.id} className="flex items-center" title={state.name}>
                    <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                    {members.length > 1 && column.defaultState === state.id && (
                        <ArrowRight size={14} aria-label={"Dropped cards become " + state.name} />
                    )}
                </span>
            ))}
        </span>
    )
}

/** Without its own columns, a view hides cancelled statuses by choice; with them, it shows and hides columns. */
export function ColumnToggles() {
    const { display, data, arrange, view } = useBoard()
    const editor = useColumnEditor()
    if (!view.ownColumns)
        return (
            <Toggle
                checked={!!display.showCancelled}
                toggle={() => arrange({ showCancelled: !display.showCancelled })}
            >
                Show cancelled
            </Toggle>
        )
    const columns = startColumns(display, data.states)
    const notShown = leftOut(columns, data.states)
    const save = (next: typeof columns) =>
        arrange({ columns: next, removed: leftOut(next, data.states).map((state) => state.id) })
    return (
        <fieldset className="grid gap-2">
            <legend className="sr-only">Columns</legend>
            {columns.map((column, at) => (
                <Toggle
                    key={column.id}
                    checked={!column.hidden}
                    toggle={() =>
                        save(
                            columns.map((one, i) =>
                                i === at ? { ...one, hidden: !one.hidden } : one,
                            ),
                        )
                    }
                >
                    <span className="min-w-0 truncate">{column.name}</span>
                    <Statuses column={column} states={data.states} />
                </Toggle>
            ))}
            {notShown.map((state) => (
                <Toggle
                    key={state.id}
                    checked={false}
                    toggle={() => save([...columns, ownColumn(state)])}
                >
                    <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                    <span className="min-w-0 truncate text-ink-faint">
                        {state.name} (no column, hidden)
                    </span>
                </Toggle>
            ))}
            <Button variant="outline" size="sm" onClick={editor.open}>
                <Columns3 />
                Edit columns
            </Button>
            {editor.dialog}
        </fieldset>
    )
}

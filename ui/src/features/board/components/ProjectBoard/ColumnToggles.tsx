import { Button } from "@kam/ui"
import { ArrowRight, Columns3 } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import type { State, ViewColumn } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { leftOut, ownColumn, startColumns, useColumnEditor } from "./ColumnEditor"
import { DisplayHeading, SwitchRow } from "./DisplayParts"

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
            <div className="mt-2">
                <SwitchRow
                    checked={!!display.showCancelled}
                    onChange={() => arrange({ showCancelled: !display.showCancelled })}
                >
                    Show cancelled
                </SwitchRow>
            </div>
        )
    const columns = startColumns(display, data.states)
    const notShown = leftOut(columns, data.states)
    const save = (next: typeof columns) =>
        arrange({ columns: next, removed: leftOut(next, data.states).map((state) => state.id) })
    return (
        <div role="group" aria-labelledby="display-columns" className="grid gap-px">
            <DisplayHeading id="display-columns">Columns</DisplayHeading>
            {columns.map((column, at) => (
                <SwitchRow
                    key={column.id}
                    checked={!column.hidden}
                    onChange={() =>
                        save(
                            columns.map((one, i) =>
                                i === at ? { ...one, hidden: !one.hidden } : one,
                            ),
                        )
                    }
                >
                    <span className="min-w-0 truncate">{column.name}</span>
                    <Statuses column={column} states={data.states} />
                </SwitchRow>
            ))}
            {notShown.map((state) => (
                <SwitchRow
                    key={state.id}
                    checked={false}
                    onChange={() => save([...columns, ownColumn(state)])}
                >
                    <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                    <span className="min-w-0 truncate text-ink-faint">
                        {state.name} (no column, hidden)
                    </span>
                </SwitchRow>
            ))}
            <Button variant="outline" size="sm" className="mt-1.5" onClick={editor.open}>
                <Columns3 />
                Edit columns
            </Button>
            {editor.dialog}
        </div>
    )
}

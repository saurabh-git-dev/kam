import { WorkflowIcon } from "@kam/ui/workflow"
import { useBoard } from "../../hooks/useBoardContext"
import { leftOut, ownColumn, startColumns } from "./ColumnEditor"

/** One column or status with a checkbox for whether it shows. */
const row = (
    key: string,
    icon: string | undefined,
    color: string | undefined,
    name: string,
    checked: boolean,
    toggle: () => void,
) => (
    <label key={key} className="flex items-center gap-2 py-0.5">
        <input type="checkbox" checked={checked} onChange={toggle} />
        <WorkflowIcon icon={icon} color={color} size={13} />
        <span className="min-w-0 truncate">{name}</span>
    </label>
)

/**
 * In Display: every column of the view with whether it shows, hidden ones too, and the statuses in no column, which
 * come back as a column of their own. Without its own columns, a view hides cancelled ones by choice.
 */
export function ColumnToggles() {
    const { display, data, arrange, view } = useBoard()
    if (!view.ownColumns)
        return (
            <label>
                <input
                    type="checkbox"
                    checked={!!display.showCancelled}
                    onChange={(e) => arrange({ showCancelled: e.target.checked })}
                />{" "}
                Show cancelled
            </label>
        )
    const columns = startColumns(display, data.states)
    const notShown = leftOut(columns, data.states)
    const save = (next: typeof columns) =>
        arrange({ columns: next, removed: leftOut(next, data.states).map((state) => state.id) })
    return (
        <fieldset className="grid gap-0.5">
            <legend className="mb-1 text-xs text-muted">Columns</legend>
            {columns.map((column, at) =>
                row(column.id, column.icon, column.color, column.name, !column.hidden, () =>
                    save(
                        columns.map((one, i) => (i === at ? { ...one, hidden: !one.hidden } : one)),
                    ),
                ),
            )}
            {notShown.map((state) =>
                row(state.id, state.icon, state.color, state.name + " (no column)", false, () =>
                    save([...columns, ownColumn(state)]),
                ),
            )}
        </fieldset>
    )
}

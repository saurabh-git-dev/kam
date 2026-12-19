import { WorkflowIcon } from "@kam/ui/workflow"
import { useBoard } from "../../hooks/useBoardContext"
import { startColumns } from "./ColumnEditor"

/**
 * The statuses to show, under the view's columns. Ticking a column ticks all its statuses; ticking some of them
 * leaves the column half ticked. Nothing ticked shows every status the view shows.
 */
export function StatusFilter() {
    const { data, display, arrange, view } = useBoard()
    const picked = view.pickedStates
    const pick = (ids: string[], on: boolean) => {
        const next = new Set(picked)
        for (const id of ids) {
            if (on) next.add(id)
            else next.delete(id)
        }
        arrange({ states: data.states.filter((s) => next.has(s.id)).map((s) => s.id), state: "" })
    }
    if (!data.states.length) return null
    return (
        <fieldset className="grid gap-0.5">
            <legend>Status</legend>
            {startColumns(display, data.states).map((column) => {
                const members = column.states.flatMap(
                    (id) => data.states.find((s) => s.id === id) ?? [],
                )
                if (!members.length) return null
                const ticked = members.filter((s) => picked.has(s.id)).length
                const several = members.length > 1
                return (
                    <div key={column.id} className="grid gap-0.5">
                        {several && (
                            <label className="flex items-center gap-2 font-medium">
                                <input
                                    type="checkbox"
                                    className="w-auto"
                                    checked={ticked === members.length}
                                    ref={(box) => {
                                        if (box)
                                            box.indeterminate =
                                                ticked > 0 && ticked < members.length
                                    }}
                                    onChange={(e) => pick(column.states, e.target.checked)}
                                />
                                <WorkflowIcon icon={column.icon} color={column.color} />
                                {column.name}
                                <span className="text-xs font-normal text-muted">column</span>
                            </label>
                        )}
                        {members.map((state) => (
                            <label
                                key={state.id}
                                className={"flex items-center gap-2" + (several ? " pl-5" : "")}
                            >
                                <input
                                    type="checkbox"
                                    className="w-auto"
                                    checked={picked.has(state.id)}
                                    onChange={(e) => pick([state.id], e.target.checked)}
                                />
                                <WorkflowIcon icon={state.icon} color={state.color} />
                                {state.name}
                                {column.hidden && (
                                    <span className="text-xs text-muted">hidden</span>
                                )}
                            </label>
                        ))}
                    </div>
                )
            })}
        </fieldset>
    )
}

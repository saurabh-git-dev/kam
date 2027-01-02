import { WorkflowIcon } from "@kam/ui/workflow"
import type { Column } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoard"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { OlderButton } from "./CardParts"
import { ColumnHeader } from "./ColumnHeader"
import { ColumnMenu } from "./ColumnMenu"
import { useDrawnToTarget } from "./ColumnUpdates"
import { WorkCard } from "./WorkCard"

export function ColumnCards({ column, list = false }: { column: Column; list?: boolean }) {
    const byStatus = column.sort === "status" && (column.states?.length ?? 0) > 1
    const { drawn, end } = useDrawnCount(column.items.length, {
        atLeast: useDrawnToTarget(column),
    })
    return (
        <ul className={list ? "grid" : "grid gap-2"}>
            {column.items.slice(0, drawn).map((item, i) => {
                const state = column.states?.find((s) => s.id === item.stateId)
                const starts = byStatus && state && column.items[i - 1]?.stateId !== item.stateId
                return [
                    starts && (
                        <li
                            key={"status-" + state.id}
                            className={
                                "flex items-center gap-1.5 pt-1 text-sm font-medium text-ink-faint " +
                                (list ? "px-4 pb-1" : "px-1")
                            }
                        >
                            <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                            {state.name} ·{" "}
                            {column.items.filter((one) => one.stateId === state.id).length}
                        </li>
                    ),
                    <WorkCard key={item.id} column={column} item={item} />,
                ]
            })}
            {drawn < column.items.length && <li ref={end} aria-hidden className="h-px" />}
        </ul>
    )
}

export function Lanes() {
    const { view, moves } = useBoard()
    return (
        <div className="flex min-h-full gap-2 pt-3 pb-6">
            {view.columns.map((column) => (
                <section
                    key={column.id}
                    aria-label={column.name}
                    {...moves.dropTarget(column)}
                    className={
                        "min-w-64 flex-1 rounded-lg p-0.5" +
                        (moves.over === column.id ? " bg-primary-soft" : "")
                    }
                >
                    <ColumnHeader column={column} menu={<ColumnMenu column={column} />} />
                    <ColumnCards column={column} />
                    {column.states && <OlderButton stateIds={column.states.map((s) => s.id)} />}
                </section>
            ))}
        </div>
    )
}

import { WorkflowIcon } from "@kam/ui/workflow"
import type { Column } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoardContext"
import { useDrawnCount } from "../../../../shared/lib/drawnCount"
import { OlderButton } from "./CardParts"
import { ColumnHeader, StatusDrops } from "./ColumnHeader"
import { ColumnMenu } from "./ColumnMenu"
import { WorkCard } from "./WorkCard"

/** The cards of a column. Sorted by status, a thin heading starts each status. */
export function ColumnCards({ column, list = false }: { column: Column; list?: boolean }) {
    const byStatus = column.sort === "status" && (column.states?.length ?? 0) > 1
    const { drawn, end } = useDrawnCount(column.items.length)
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
                                "flex items-center gap-1.5 pt-1 text-xs font-medium text-muted " +
                                (list ? "px-4.5 pb-1" : "px-1")
                            }
                        >
                            <WorkflowIcon icon={state.icon} color={state.color} size={12} />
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

/** The board layout: a lane per group, side by side, with the cards in it. */
export function Lanes() {
    const { view, moves } = useBoard()
    return (
        <div className="flex min-h-full gap-3 pb-6">
            {view.columns.map((column) => (
                <section
                    key={column.id}
                    aria-label={column.name}
                    {...moves.dropTarget(column)}
                    className={
                        "min-w-51.5 flex-1 max-[721px]:min-w-[75vw]" +
                        (moves.over === column.id ? " rounded-[9px] outline outline-(--link)" : "")
                    }
                >
                    <ColumnHeader column={column} menu={<ColumnMenu column={column} />} />
                    <StatusDrops column={column} />
                    <ColumnCards column={column} />
                    {column.states && <OlderButton stateIds={column.states.map((s) => s.id)} />}
                </section>
            ))}
        </div>
    )
}

import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { sortNames, type Column } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoardContext"
import { useColumnOlder } from "./CardParts"

const sortLabel = (sort: string) =>
    sort === "status" ? "status" : (sortNames[sort as keyof typeof sortNames] ?? sort).toLowerCase()

/** A column's name, icon and count, with its menu and +. */
export function ColumnHeader({ column, menu }: { column: Column; menu?: React.ReactNode }) {
    const { data, moves, openCreate, display } = useBoard()
    const columnOlder = useColumnOlder()
    const sorted = column.sort && column.sort !== "manual" && column.sort !== display.sort
    return (
        <div className="sticky top-0 z-1 bg-(--board)">
            <h2
                {...moves.headingTarget(column)}
                className="flex h-11 items-center gap-1.75 px-1 font-semibold"
            >
                {column.states && <WorkflowIcon icon={column.icon} color={column.color} />}{" "}
                {column.name}{" "}
                <span className="text-xs font-normal text-muted">
                    {column.items.length + columnOlder(column)}
                </span>
                {column.isNew && (
                    <span className="rounded-sm bg-primary/12 px-1 text-[10px] font-medium text-primary">
                        New
                    </span>
                )}
                <span className="ml-auto flex items-center">
                    {menu}
                    {data.canEdit && column.states && (
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label={"Add to " + column.name}
                            onClick={() => openCreate(column.states![0].id)}
                        >
                            <Plus size={15} />
                        </Button>
                    )}
                </span>
            </h2>
            {sorted && (
                <p className="px-1 pb-1 text-xs text-muted">Sorted by {sortLabel(column.sort!)}</p>
            )}
        </div>
    )
}

/** While a card is over a column of several statuses, one target per status: where it lands decides its status. */
export function StatusDrops({ column }: { column: Column }) {
    const { moves } = useBoard()
    if ((column.states?.length ?? 0) < 2 || !moves.dragOver(column)) return null
    return (
        <div className="mb-2 grid gap-1.5">
            {column.states!.map((state) => (
                <div
                    key={state.id}
                    {...moves.dropTarget(column, undefined, state.id)}
                    className={
                        "flex min-h-14 items-center gap-1.5 rounded-[9px] border border-dashed border-line px-3 py-4 text-sm text-muted" +
                        (moves.over === column.id + "#" + state.id
                            ? " border-(--link) bg-primary/8 text-foreground"
                            : "")
                    }
                >
                    <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                    {state.name}
                </div>
            ))}
        </div>
    )
}

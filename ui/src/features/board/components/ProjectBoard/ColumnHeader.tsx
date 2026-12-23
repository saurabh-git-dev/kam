import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { sortNames, type Column } from "../../../items/boardDisplay"
import { useBoard } from "../../hooks/useBoardContext"
import { useColumnOlder } from "./CardParts"
import { ColumnDot } from "./ColumnUpdates"

const sortLabel = (sort: string) =>
    sort === "status" ? "status" : (sortNames[sort as keyof typeof sortNames] ?? sort).toLowerCase()

export function ColumnHeader({ column, menu }: { column: Column; menu?: React.ReactNode }) {
    const { data, moves, openCreate, display } = useBoard()
    const columnOlder = useColumnOlder()
    const sorted = column.sort && column.sort !== "manual" && column.sort !== display.sort
    // New items from the column's + start in its default, when it has one.
    const preset =
        (column.states?.length ?? 0) > 1
            ? column.states!.find((state) => state.id === column.viewColumn?.defaultState)
            : undefined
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
                <ColumnDot column={column} />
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
                            onClick={() => openCreate((preset ?? column.states![0]).id)}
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

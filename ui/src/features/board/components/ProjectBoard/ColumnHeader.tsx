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
    // Several statuses with one marked default: a card dropped in from elsewhere takes it.
    const preset =
        (column.states?.length ?? 0) > 1
            ? column.states!.find((state) => state.id === column.viewColumn?.default)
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
            {preset && (
                <p
                    className="flex items-center gap-1 px-1 pb-1 text-xs text-muted"
                    title="Cards dropped in from another column take this status"
                >
                    Drops become
                    <WorkflowIcon icon={preset.icon} color={preset.color} size={12} />
                    <span className="text-foreground">{preset.name}</span>
                </p>
            )}
            {sorted && (
                <p className="px-1 pb-1 text-xs text-muted">Sorted by {sortLabel(column.sort!)}</p>
            )}
        </div>
    )
}

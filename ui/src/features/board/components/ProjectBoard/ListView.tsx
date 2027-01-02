import { useBoard } from "../../hooks/useBoard"
import { WorkflowIcon } from "@kam/ui/workflow"
import { OlderButton, useColumnOlder } from "./CardParts"
import { ColumnMenu } from "./ColumnMenu"
import { ColumnDot } from "./ColumnUpdates"
import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ColumnCards } from "./Lanes"

export function ListView() {
    const { view, moves, display, data, openCreate } = useBoard()
    const columnOlder = useColumnOlder()
    return (
        <div className="mx-auto w-full max-w-350 min-w-0">
            {view.columns
                .filter((column) => column.items.length || columnOlder(column))
                .map((column) => (
                    <section key={column.id} aria-label={column.name} {...moves.dropTarget(column)}>
                        {display.group !== "none" && (
                            <h2
                                {...moves.headingTarget(column)}
                                className={
                                    "sticky top-0 z-1 flex h-row items-center gap-2 border-b border-line bg-sub px-4 font-semibold" +
                                    (moves.over === column.id ? " text-primary-text" : "")
                                }
                            >
                                {column.states && (
                                    <WorkflowIcon icon={column.icon} color={column.color} />
                                )}
                                {column.name}{" "}
                                <span className="font-medium text-ink-faint tabular-nums">
                                    {column.items.length + columnOlder(column)}
                                </span>
                                <ColumnDot column={column} />
                                <span className="ml-auto flex items-center font-normal">
                                    <ColumnMenu column={column} />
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
                        )}
                        <ColumnCards column={column} list />
                        {column.states && (
                            <OlderButton
                                stateIds={column.states.map((s) => s.id)}
                                name={column.name}
                            />
                        )}
                    </section>
                ))}
        </div>
    )
}

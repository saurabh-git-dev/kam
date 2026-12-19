import { useBoard } from "../../hooks/useBoardContext"
import { WorkflowIcon } from "@kam/ui/workflow"
import { OlderButton, useColumnOlder } from "./CardParts"
import { ColumnMenu } from "./ColumnMenu"
import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ColumnCards } from "./Lanes"

/** The list layout: the items one below the other, under the name of their group, with its menu and +. */
export function ListView() {
    const { view, moves, display, data, openCreate } = useBoard()
    const columnOlder = useColumnOlder()
    return (
        <div className="min-w-0">
            {view.columns
                .filter((column) => column.items.length || columnOlder(column))
                .map((column) => (
                    <section key={column.id} aria-label={column.name} {...moves.dropTarget(column)}>
                        {display.group !== "none" && (
                            <h2
                                {...moves.headingTarget(column)}
                                className={
                                    "sticky top-0 z-1 mb-2 flex h-11 items-center gap-1.75 bg-(--board) px-4 font-medium" +
                                    (moves.over === column.id ? " text-accent" : "")
                                }
                            >
                                {column.states && (
                                    <WorkflowIcon icon={column.icon} color={column.color} />
                                )}
                                {column.name}{" "}
                                <span className="text-muted">
                                    {column.items.length + columnOlder(column)}
                                </span>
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

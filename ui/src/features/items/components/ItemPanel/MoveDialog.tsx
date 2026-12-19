import { Button, cn, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useMoveItem } from "../../hooks/useMoveItem"
import { Left, Option, ProjectChoice, TargetChoices } from "./MoveParts"
import { propertyGrid, propertyParts } from "./styles"

/**
 * Moves the item to another project (ATL-268): the project, and the status, labels, assignees, cycle and module it
 * takes there, picked as in the open item. It keeps its comments, history and files, and its old key leads to it.
 */
export function MoveDialog({
    url,
    itemKey,
    close,
}: {
    url: string
    itemKey: string
    close: () => void
}) {
    const router = useRouter()
    // The item opens again in the board of its new project.
    const move = useMoveItem(url, (moved) =>
        router.history.push(
            "/projects/" + encodeURIComponent(moved.project) + "?item=" + moved.key,
        ),
    )
    const { shown, picks, change, target } = move
    const subItems = shown?.subItems ?? 0
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent className="max-h-[calc(100dvh-2rem)] gap-3 overflow-y-auto sm:max-w-md">
                <DialogTitle>Move {itemKey} to another project</DialogTitle>
                <DialogDescription>
                    It gets a new key there. Comments, history and files go with it, and {itemKey}{" "}
                    still leads to it.
                </DialogDescription>
                <form
                    className="grid min-w-0 gap-3"
                    onSubmit={(event) => {
                        event.preventDefault()
                        move.submit()
                    }}
                >
                    <div className={cn(propertyGrid, propertyParts, "text-xs")}>
                        <ProjectChoice move={move} />
                        <TargetChoices move={move} />
                    </div>
                    {!move.loading && move.projects.length === 0 && (
                        <p className="text-sm text-muted">
                            There is no other project where you can change work.
                        </p>
                    )}
                    {subItems > 0 && (
                        <Option
                            name={
                                "Leave " +
                                (subItems === 1 ? "its sub-item" : "its " + subItems + " sub-items")
                            }
                            about="They stay here, without this parent. Otherwise they move along."
                            checked={picks.leaveSubItems}
                            onChange={(leaveSubItems) => change({ leaveSubItems })}
                        />
                    )}
                    {shown && shown.relations > 0 && (
                        <Option
                            name="Skip relations"
                            about={
                                "Drops its " +
                                (shown.relations === 1 ? "link" : shown.relations + " links") +
                                " to other work. Otherwise they stay."
                            }
                            checked={picks.skipRelations}
                            onChange={(skipRelations) => change({ skipRelations })}
                        />
                    )}
                    {shown && (
                        <Left
                            dropped={shown.dropped}
                            unwatched={shown.unwatched}
                            project={target}
                        />
                    )}
                    <ErrorText error={move.error} className="text-sm text-destructive" />
                    <footer className="flex justify-end gap-2">
                        <Button type="button" variant="ghost" onClick={close}>
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            disabled={!shown || !picks.stateId || move.move.isPending}
                        >
                            {move.move.isPending ? "Moving…" : "Move"}
                        </Button>
                    </footer>
                </form>
            </DialogContent>
        </Dialog>
    )
}

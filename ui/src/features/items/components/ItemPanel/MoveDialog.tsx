import {
    Button,
    cn,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useMoveItem } from "../../hooks/useMoveItem"
import { Left, Option, ProjectChoice, TargetChoices } from "./MoveParts"
import { propertyGrid, propertyParts } from "./styles"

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
    const move = useMoveItem(url, (moved) =>
        router.history.push(
            "/projects/" + encodeURIComponent(moved.project) + "?item=" + moved.key,
        ),
    )
    const { shown, picks, change, target } = move
    const subItems = shown?.subItems ?? 0
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent size="sm" className="gap-3">
                <DialogHeader>
                    <DialogTitle>Move {itemKey} to another project</DialogTitle>
                    <DialogDescription>
                        It gets a new key there. Comments, history and files go with it, and{" "}
                        {itemKey} still leads to it.
                    </DialogDescription>
                </DialogHeader>
                <form
                    className="contents"
                    onSubmit={(event) => {
                        event.preventDefault()
                        move.submit()
                    }}
                >
                    <DialogBody className="min-w-0 gap-3">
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
                                    (subItems === 1
                                        ? "its sub-item"
                                        : "its " + subItems + " sub-items")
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
                    </DialogBody>
                    <DialogFooter>
                        <Button type="button" variant="ghost" onClick={close}>
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            disabled={!shown || !picks.stateId || move.move.isPending}
                        >
                            {move.move.isPending ? "Moving…" : "Move"}
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}

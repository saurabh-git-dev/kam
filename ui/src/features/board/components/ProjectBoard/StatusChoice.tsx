import { Button, Dialog, DialogContent, DialogTitle } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useBoard } from "../../hooks/useBoardContext"

/**
 * After a card is dropped on a column of several statuses away from their targets: a dialog with the item's key and
 * title, and one button per status of that column. Esc or Cancel leaves it where it was.
 */
export function StatusChoice() {
    const { moves, data } = useBoard()
    const asking = moves.asking
    const title = asking && data.items.find((item) => item.id === asking.id)?.title
    return (
        <Dialog open={!!asking} onOpenChange={(open) => !open && moves.answer(null)}>
            <DialogContent className="max-w-sm">
                {asking && (
                    <>
                        <DialogTitle className="grid gap-1">
                            <span className="text-xs font-medium text-muted-foreground">
                                {asking.key}
                            </span>
                            <span className="text-base/snug">{title}</span>
                        </DialogTitle>
                        <p className="mt-3 text-sm text-muted">
                            Which status of “{asking.column.name}” does it move to?
                        </p>
                        <div className="mt-2 grid gap-1.5">
                            {asking.column.states!.map((state, i) => (
                                <Button
                                    key={state.id}
                                    variant="outline"
                                    className="justify-start"
                                    autoFocus={i === 0}
                                    onClick={() => moves.answer(state.id)}
                                >
                                    <WorkflowIcon icon={state.icon} color={state.color} size={14} />
                                    {state.name}
                                </Button>
                            ))}
                        </div>
                        <div className="mt-4 flex justify-end">
                            <Button variant="ghost" onClick={() => moves.answer(null)}>
                                Cancel
                            </Button>
                        </div>
                    </>
                )}
            </DialogContent>
        </Dialog>
    )
}

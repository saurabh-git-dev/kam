import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useBoard } from "../../hooks/useBoard"

export function StatusChoice() {
    const { moves, data } = useBoard()
    const asking = moves.asking
    const title = asking && data.items.find((item) => item.id === asking.id)?.title
    return (
        <Dialog open={!!asking} onOpenChange={(open) => !open && moves.answer(null)}>
            <DialogContent size="sm">
                {asking && (
                    <>
                        <DialogHeader>
                            <DialogTitle className="grid gap-1">
                                <span className="text-xs font-medium text-ink-faint">
                                    {asking.key}
                                </span>
                                <span className="text-base/snug">{title}</span>
                            </DialogTitle>
                        </DialogHeader>
                        <DialogBody className="gap-2">
                            <p className="text-sm text-ink-faint">
                                Which status of “{asking.column.name}” does it move to?
                            </p>
                            <div className="grid gap-1.5">
                                {asking.column.states!.map((state, i) => (
                                    <Button
                                        key={state.id}
                                        variant="outline"
                                        className="justify-start"
                                        autoFocus={i === 0}
                                        onClick={() => moves.answer(state.id)}
                                    >
                                        <WorkflowIcon
                                            icon={state.icon}
                                            color={state.color}
                                            size={14}
                                        />
                                        {state.name}
                                    </Button>
                                ))}
                            </div>
                        </DialogBody>
                        <DialogFooter>
                            <Button variant="secondary" onClick={() => moves.answer(null)}>
                                Cancel
                            </Button>
                        </DialogFooter>
                    </>
                )}
            </DialogContent>
        </Dialog>
    )
}

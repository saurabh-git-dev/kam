import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { Item } from "../../../items/boardDisplay"
import type { PlansState } from "../../hooks/usePlans"
import { AddItems } from "./AddItems"
import { MoveItems } from "./MoveItems"
import { PlanForm } from "./PlanForm"
import { form } from "./styles"
import { count, dialogTitle, type Kind, type Plan } from "./words"

export function PlanDialog({
    kind,
    state,
    plans,
    items,
    projectKey,
}: {
    kind: Kind
    state: PlansState
    plans: Plan[]
    items: Item[]
    projectKey: string
}) {
    const { dialog, row, write, save } = state
    if (!dialog) return null
    const close = () => state.open(null)
    const busy = write.isPending
    return (
        <Dialog open onOpenChange={(next) => !next && close()}>
            <DialogContent size="sm" className="**:data-[slot=native-select-wrapper]:w-full">
                <DialogHeader>
                    <DialogTitle>{dialogTitle(dialog, kind)}</DialogTitle>
                </DialogHeader>
                <ErrorText error={write.error} />
                {dialog.form === "edit" && (
                    <PlanForm
                        kind={kind}
                        plan={dialog.plan}
                        busy={busy}
                        save={save}
                        close={close}
                    />
                )}
                {dialog.form === "delete" && row && (
                    <form
                        className={form}
                        onSubmit={(event) => {
                            event.preventDefault()
                            save({ remove: row.plan.id })
                        }}
                    >
                        <DialogBody>
                            <p>
                                {row.planned.length
                                    ? "Its " +
                                      count(row.planned.length, "item") +
                                      " will stay, without a " +
                                      kind +
                                      "."
                                    : "It has no work items."}{" "}
                                This can’t be undone.
                            </p>
                        </DialogBody>
                        <DialogFooter>
                            <Button type="button" variant="outline" autoFocus onClick={close}>
                                Cancel
                            </Button>
                            <Button type="submit" variant="destructive" disabled={busy}>
                                Delete {kind}
                            </Button>
                        </DialogFooter>
                    </form>
                )}
                {dialog.form === "add" && (
                    <AddItems
                        kind={kind}
                        plan={dialog.plan!}
                        cycles={kind === "cycle" ? plans : []}
                        items={items.filter(state.isOpen)}
                        projectKey={projectKey}
                        busy={busy}
                        save={save}
                    />
                )}
                {dialog.form === "move" && row && (
                    <MoveItems
                        plan={row.plan}
                        items={row.planned.filter(state.isOpen)}
                        others={state.rows
                            .filter((one) => one.tab !== "completed")
                            .map((one) => one.plan)}
                        busy={busy}
                        save={save}
                        close={close}
                    />
                )}
            </DialogContent>
        </Dialog>
    )
}

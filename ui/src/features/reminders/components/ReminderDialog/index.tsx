import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Stepper,
} from "@kam/ui"
import {
    addReminderOptions,
    changeReminderOptions,
    reminderKeys,
} from "../../../../shared/api/hooks/reminders"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { inputOf, useReminderForm, type Draft } from "../../hooks/useReminderForm"
import { More } from "./More"
import { What } from "./What"
import { When } from "./When"
import { Where } from "./Where"

const steps = ["What", "When", "Where"]

/** New or Edit: what it says, when it runs and where it goes, one step at a time. */
export function ReminderDialog({
    workspace,
    start,
    editing,
    close,
}: {
    workspace: string
    start: Draft
    editing?: string
    close: () => void
}) {
    const form = useReminderForm(start)
    const { step, setStep, ready, draft } = form
    const refresh = [reminderKeys.all(workspace)]
    const add = useAction(addReminderOptions(), refresh, close)
    const edit = useAction(changeReminderOptions(), refresh, close)
    const saving = add.isPending || edit.isPending
    function save() {
        const { kind: _kind, ...body } = inputOf(draft)
        if (editing)
            edit.mutate({
                reminder: editing,
                body: { ...body, onlyMe: draft.dropPlace || undefined },
            })
        else add.mutate(inputOf(draft))
    }
    const last = step === steps.length - 1
    const waiting = ready.findIndex((ok) => !ok)
    const reached = waiting < 0 ? steps.length - 1 : waiting
    return (
        <Dialog open onOpenChange={(open) => !open && close()}>
            <DialogContent size="md">
                <DialogHeader>
                    <DialogTitle>{editing ? "Edit reminder" : "New reminder"}</DialogTitle>
                    <Stepper
                        steps={steps}
                        current={step}
                        reached={reached}
                        onStep={setStep}
                        className="mt-3"
                    />
                </DialogHeader>
                <DialogBody className="sm:min-h-104">
                    {step === 0 && <What form={form} editing={!!editing} />}
                    {step === 1 && <When form={form} />}
                    {step === 2 && (
                        <>
                            <Where form={form} workspace={workspace} />
                            <More form={form} workspace={workspace} />
                        </>
                    )}
                    <ErrorText error={add.error ?? edit.error} />
                </DialogBody>
                <DialogFooter>
                    {step === 0 && !ready[0] && (
                        <span className="mr-auto text-xs text-ink-faint">
                            Give it a title and a text to go on.
                        </span>
                    )}
                    {step > 0 ? (
                        <Button variant="secondary" onClick={() => setStep(step - 1)}>
                            Back
                        </Button>
                    ) : (
                        <Button variant="secondary" onClick={close}>
                            Cancel
                        </Button>
                    )}
                    {last ? (
                        <Button disabled={saving} onClick={save}>
                            {saving ? "Saving…" : editing ? "Save changes" : "Create reminder"}
                        </Button>
                    ) : (
                        <Button disabled={!ready[step]} onClick={() => setStep(step + 1)}>
                            Next
                        </Button>
                    )}
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}

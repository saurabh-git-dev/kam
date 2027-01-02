import type { TwoStepAnswer } from "@kam/api"
import {
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { settingsSteps } from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { TwoStepSettingsState, Todo } from "../../hooks/useTwoStepSettings"
import { Add } from "./Add"
import { ProofStep } from "./ProofStep"
import { RecoveryCodes } from "./RecoveryCodes"
import { aboutRecovery, titles, ways } from "./ways"

export function TwoStepDialog({
    data,
    state,
}: {
    data: TwoStepAnswer
    state: TwoStepSettingsState
}) {
    const { todo, codes, close } = state
    return (
        <Dialog open={todo !== null} onOpenChange={(open) => !open && close()}>
            <DialogContent size="sm" className="**:[[role=alert]:not([data-slot])]:p-0">
                {codes && (
                    <>
                        <DialogHeader>
                            <DialogTitle>Save your recovery codes</DialogTitle>
                            <DialogDescription>{aboutRecovery}</DialogDescription>
                        </DialogHeader>
                        <DialogBody>
                            <RecoveryCodes codes={codes} onDone={close} />
                        </DialogBody>
                    </>
                )}
                {!codes && !data.proved && (
                    <DialogBody>
                        <ProofStep onDone={state.proved} />
                    </DialogBody>
                )}
                {!codes && data.proved && todo && "add" in todo && (
                    <>
                        <DialogHeader>
                            <DialogTitle>{titles[todo.add]}</DialogTitle>
                            <DialogDescription>
                                {todo.add === "app"
                                    ? "Use any authenticator app. Then enter the code it shows."
                                    : ways[todo.add].about}
                            </DialogDescription>
                        </DialogHeader>
                        <DialogBody>
                            <Add
                                kind={todo.add}
                                address={data.address}
                                paths={settingsSteps}
                                onDone={async (made) => {
                                    await state.refresh()
                                    if (made.length) state.setCodes(made)
                                    else close()
                                }}
                            />
                        </DialogBody>
                    </>
                )}
                {!codes && data.proved && todo && !("add" in todo) && (
                    <Change data={data} state={state} todo={todo} />
                )}
            </DialogContent>
        </Dialog>
    )
}

function Change({
    data,
    state,
    todo,
}: {
    data: TwoStepAnswer
    state: TwoStepSettingsState
    todo: Exclude<Todo, { add: unknown }>
}) {
    const { remove, recovery, close } = state
    const busy = remove.isPending || recovery.isPending
    let title = "Make new recovery codes?"
    let about = "The codes you have now stop working."
    if ("remove" in todo) {
        title = "Remove " + todo.name + "?"
        const last =
            data.usable.length === 1 && (todo.remove !== "passkey" || data.passkeys.length === 1)
        about = last
            ? "It is your last one. Your password alone is then enough to sign in."
            : "It can’t be used to sign in any more."
    }
    return (
        <>
            <DialogHeader>
                <DialogTitle>{title}</DialogTitle>
                <DialogDescription>{about}</DialogDescription>
            </DialogHeader>
            <ErrorText error={remove.error ?? recovery.error} />
            <DialogFooter>
                <Button variant="outline" onClick={close}>
                    Cancel
                </Button>
                <Button
                    variant={"remove" in todo ? "destructive" : "default"}
                    disabled={busy}
                    onClick={() =>
                        "remove" in todo
                            ? remove.mutate({ kind: todo.remove, id: todo.id })
                            : recovery.mutate()
                    }
                >
                    {"remove" in todo ? "Remove" : "Make new codes"}
                </Button>
            </DialogFooter>
        </>
    )
}

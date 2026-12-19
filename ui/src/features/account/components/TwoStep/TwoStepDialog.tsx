import type { TwoStepAnswer } from "@kam/api"
import { Button, Dialog, DialogContent, DialogDescription, DialogTitle } from "@kam/ui"
import { settingsSteps } from "../../../../shared/api/hooks/auth"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { TwoStepSettingsState, Todo } from "../../hooks/useTwoStepSettings"
import { Add } from "./Add"
import { ProofStep } from "./ProofStep"
import { RecoveryCodes } from "./RecoveryCodes"
import { aboutRecovery, titles, ways } from "./ways"

/** The one change open in the two-step settings: confirming it is them first, then adding, removing or new codes. */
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
            <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-md **:[[role=alert]]:p-0">
                {codes && (
                    <>
                        <DialogTitle>Save your recovery codes</DialogTitle>
                        <DialogDescription>{aboutRecovery}</DialogDescription>
                        <RecoveryCodes codes={codes} onDone={close} />
                    </>
                )}
                {!codes && !data.proved && <ProofStep onDone={state.proved} />}
                {!codes && data.proved && todo && "add" in todo && (
                    <>
                        <DialogTitle>{titles[todo.add]}</DialogTitle>
                        <DialogDescription>
                            {todo.add === "app"
                                ? "Use any authenticator app. Then enter the code it shows."
                                : ways[todo.add].about}
                        </DialogDescription>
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
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>{about}</DialogDescription>
            <ErrorText error={remove.error ?? recovery.error} />
            <div className="flex justify-end gap-2">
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
            </div>
        </>
    )
}

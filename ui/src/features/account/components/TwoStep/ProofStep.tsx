import { DialogDescription, DialogTitle } from "@kam/ui"
import { ConfirmItsYou } from "./ConfirmItsYou"

/** The step of a dialog that asks someone to confirm that it is them, with why, before what they asked for. */
export function ProofStep({
    why,
    onDone,
    onLeave,
}: {
    why?: string
    onDone: () => void
    onLeave?: () => void
}) {
    return (
        <>
            <DialogTitle>Confirm that it is you</DialogTitle>
            <DialogDescription>
                {why && why + " "}This stays confirmed for 10 minutes.
            </DialogDescription>
            <ConfirmItsYou onDone={onDone} onLeave={onLeave} />
        </>
    )
}

import { DialogDescription, DialogTitle } from "@kam/ui"
import { ConfirmItsYou } from "./ConfirmItsYou"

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

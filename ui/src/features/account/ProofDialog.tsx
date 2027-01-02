import { lazy, Suspense } from "react"
import { Dialog, DialogBody, DialogContent } from "@kam/ui"
import { LoadingRows } from "../../shared/components/Loading"
import type { Proof } from "./hooks/useProof"

// The two-step check, with its QR code library, loads only when an action needs it.
const ProofStep = lazy(() => import("./TwoStep").then((m) => ({ default: m.ProofStep })))

/**
 * The one "Confirm that it is you" dialog, for an action that kam refused until the person confirms (useProof). The
 * action runs again once they did. onLeave runs before the browser goes to sign in again at a provider.
 */
export function ProofDialog({
    proof,
    why,
    onLeave,
}: {
    proof: Proof
    why?: string
    onLeave?: () => void
}) {
    return (
        <Dialog open={proof.asking} onOpenChange={(open) => !open && proof.cancel()}>
            <DialogContent size="sm" className="**:[[role=alert]:not([data-slot])]:p-0">
                <DialogBody>
                    <Suspense fallback={<LoadingRows label="Loading" />}>
                        <ProofStep why={why} onDone={proof.proved} onLeave={onLeave} />
                    </Suspense>
                </DialogBody>
            </DialogContent>
        </Dialog>
    )
}

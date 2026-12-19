import { useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { authKeys } from "../../../shared/api/hooks/auth"
import { Refused } from "../../../shared/lib/request"

/**
 * An action that kam refuses until the person confirms that it is them (it answers `prove`): `orAsk(again)` is the
 * action's onError, which opens the "Confirm that it is you" dialog of ProofDialog, and the action runs again once
 * they confirmed.
 */
export function useProof() {
    const client = useQueryClient()
    const [again, setAgain] = useState<(() => void) | null>(null)
    return {
        asking: again !== null,
        orAsk: (retry: () => void) => (error: Error) => {
            if (error instanceof Refused && error.prove) setAgain(() => retry)
        },
        cancel: () => setAgain(null),
        proved: () => {
            setAgain(null)
            void client.invalidateQueries({ queryKey: authKeys.twoStep() })
            again?.()
        },
    }
}

export type Proof = ReturnType<typeof useProof>

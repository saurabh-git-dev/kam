import type { MutateOptions, UseMutationOptions, UseMutationResult } from "@tanstack/react-query"
import { useAction } from "../../../shared/api/useAction"
import { authKeys } from "../../../shared/api/hooks/auth"
import { markedAccountsOptions, settingsKeys } from "../../../shared/api/hooks/settings"

// A change of roles can also change what you may do yourself, and which accounts are marked.
const settingsReads = [settingsKeys.all, authKeys.me(), markedAccountsOptions().queryKey]

export const useSettingsChange = <T, V>(
    options: UseMutationOptions<T, Error, V>,
    onDone?: (answer: T) => void,
) => useAction(options, settingsReads, onDone)

/** Several changes of one form: running one clears the errors of the others. */
export function useChangeGroup(
    changes: { isPending: boolean; error: Error | null; reset: () => void }[],
) {
    return {
        isPending: changes.some((one) => one.isPending),
        error: changes.find((one) => one.error)?.error ?? null,
        run<T, V>(
            change: UseMutationResult<T, Error, V>,
            variables: V,
            options?: MutateOptions<T, Error, V>,
        ) {
            for (const one of changes) if (one !== change) one.reset()
            change.mutate(variables, options)
        },
    }
}

import { useQueryClient, type UseMutationOptions } from "@tanstack/react-query"
import { pilotKeys, pilotSettingsKeys } from "../../../shared/api/hooks/pilot"
import { currentWorkspace } from "../../../shared/lib/batch"
import { useAction } from "../../../shared/api/useAction"

/** What a change of Pilot's settings or providers reads again: the settings and Pilot's state. */
const pilotQueries = () => [pilotSettingsKeys.all, pilotKeys.status(currentWorkspace())]

/** A change of Pilot's settings or providers, which reads them and Pilot's state again. */
export const usePilotSettingsSave = <T, V>(
    options: UseMutationOptions<T, Error, V>,
    onDone?: (answer: T, variables: V) => void,
) => useAction(options, pilotQueries(), onDone)

/** Reads Pilot's settings again also after a failure, such as a check of a key that tells what failed. */
export function useReadPilotAgain() {
    const client = useQueryClient()
    return () =>
        Promise.all(pilotQueries().map((queryKey) => client.invalidateQueries({ queryKey })))
}

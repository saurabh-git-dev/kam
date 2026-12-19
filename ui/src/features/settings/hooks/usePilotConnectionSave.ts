import { useQueryClient, type UseMutationOptions } from "@tanstack/react-query"
import { useMutation } from "@tanstack/react-query"
import { pilotSettingsKeys } from "../../../shared/api/hooks/pilot"

/**
 * A change of Pilot's services. A sign-in answers with an address and goes on at the other service; anything else
 * reads the services again and then calls after.
 */
export function usePilotConnectionSave<T, V>(
    options: UseMutationOptions<T, Error, V>,
    after?: () => void,
) {
    const client = useQueryClient()
    return useMutation({
        ...options,
        onSuccess: async (answer) => {
            const address =
                answer && typeof answer === "object" && "address" in answer ? answer.address : ""
            if (typeof address === "string" && address) return location.assign(address)
            await client.invalidateQueries({ queryKey: pilotSettingsKeys.connections })
            after?.()
        },
    })
}

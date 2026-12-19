import { useQuery } from "@tanstack/react-query"
import { aIStatusOptions } from "../../shared/api/hooks/pilot"

/** Which projects Pilot may read, and what it may do there. */
export function useAI(workspace: string) {
    return useQuery({ ...aIStatusOptions(workspace), staleTime: 60_000 })
}

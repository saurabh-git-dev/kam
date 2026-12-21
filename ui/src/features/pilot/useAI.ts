import { useQuery } from "@tanstack/react-query"
import { aIStatusOptions } from "../../shared/api/hooks/pilot"

export function useAI(workspace: string) {
    return useQuery({ ...aIStatusOptions(workspace), staleTime: 60_000 })
}

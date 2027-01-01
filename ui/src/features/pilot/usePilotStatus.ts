import { useQuery } from "@tanstack/react-query"
import { pilotStatusOptions } from "../../shared/api/hooks/pilot"

export function usePilotStatus(workspace: string, enabled = true) {
    return useQuery({ ...pilotStatusOptions(workspace), staleTime: 60_000, enabled })
}

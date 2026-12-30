import { useQuery } from "@tanstack/react-query"
import { pilotStatusOptions } from "../../shared/api/hooks/pilot"

export function usePilotStatus(workspace: string) {
    return useQuery({ ...pilotStatusOptions(workspace), staleTime: 60_000 })
}

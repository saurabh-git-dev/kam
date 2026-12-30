import { useEffect, useRef } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { pilotKeys } from "../../../shared/api/hooks/pilotKeys"
import { subSessionsOptions } from "../../../shared/api/hooks/pilotSubs"

/**
 * The sub sessions of a session as they stand now. While one works, or an answer that may start some is written, the
 * list is read again every few seconds; when one ends, the session is read once, for the result it got.
 */
export function useSubs(workspace: string, chat: string | undefined, answering: boolean) {
    const client = useQueryClient()
    const list = useQuery({
        ...subSessionsOptions(workspace, chat ?? ""),
        enabled: !!chat,
        refetchInterval: ({ state: { data } }) =>
            answering || data?.some((sub) => sub.state === "working") ? 3000 : false,
    })
    const working = list.data?.filter((sub) => sub.state === "working").length ?? 0
    const before = useRef(working)
    useEffect(() => {
        if (chat && working < before.current) {
            void client.invalidateQueries({ queryKey: pilotKeys.session(workspace, chat) })
            void client.invalidateQueries({ queryKey: pilotKeys.sessions(workspace) })
        }
        before.current = working
    }, [client, workspace, chat, working])
    return list
}

import { useQueryClient } from "@tanstack/react-query"
import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { itemKeys, itemURL } from "../../../shared/api/hooks/items"
import { projectKeys } from "../../../shared/api/hooks/projects"
import { useLiveChanges } from "../useLiveChanges"

/**
 * Keeps the board current: the project's event stream reads the board, its members and the open item again when
 * someone changes something, and the live changes mark the cards that others changed.
 */
export function useBoardLive({
    workspace,
    projectKey,
    connected,
    selected,
}: {
    workspace: string
    projectKey: string
    /** The board is shown, so it can listen. */
    connected: boolean
    /** The item open in the panel. */
    selected: string | undefined
}) {
    const client = useQueryClient()
    const live = useLiveChanges({ workspace, projectKey, connected, selected })
    const liveChanged = useRef(live.changed)
    useLayoutEffect(() => {
        liveChanged.current = live.changed
    })
    // A stream the server ended is opened again after a while. One that only lost its connection reopens by itself.
    const [reopen, setReopen] = useState(0)
    useEffect(() => {
        if (!connected) return
        const stream = new EventSource(
            "/api/v1/projects/" + encodeURIComponent(projectKey) + "/events",
        )
        let missed = reopen > 0
        let timer = 0
        function refresh() {
            void client.invalidateQueries({ queryKey: projectKeys.board(workspace, projectKey) })
            void client.invalidateQueries({ queryKey: projectKeys.members(workspace, projectKey) })
            if (selected)
                void client.invalidateQueries({
                    queryKey: itemKeys.detail(itemURL(projectKey, selected)),
                })
            if (selected)
                void client.invalidateQueries({
                    queryKey: ["development", itemURL(projectKey, selected)],
                })
            liveChanged.current()
        }
        stream.addEventListener("refresh", refresh)
        // Changes made while it was away are fetched once it is back, not on every failed attempt.
        stream.addEventListener("open", () => {
            if (missed) refresh()
            missed = false
        })
        stream.addEventListener("error", () => {
            missed = true
            if (stream.readyState !== EventSource.CLOSED) return
            // The server said no. The board finds out whether the project is still there for this person.
            void client.invalidateQueries({ queryKey: projectKeys.board(workspace, projectKey) })
            timer = window.setTimeout(() => setReopen((n) => n + 1), 10_000)
        })
        return () => {
            window.clearTimeout(timer)
            stream.close()
        }
    }, [connected, workspace, projectKey, client, selected, reopen])
    return live
}

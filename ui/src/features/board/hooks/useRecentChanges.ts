import { useQueryClient } from "@tanstack/react-query"
import { useCallback, useEffect, useRef, useState } from "react"
import { recentChangesOptions } from "../../../shared/api/hooks/projects"
import type { LiveChange } from "../liveChanges"

/**
 * What others changed since this board was loaded, whether or not it notifies the person. Only this page knows it: a
 * reload starts empty. Opening or closing an item drops what came before, so the open item has only what arrived in
 * front of the person.
 */
export function useRecentChanges({
    workspace,
    projectKey,
    connected,
    selected,
}: {
    workspace: string
    projectKey: string
    connected: boolean
    /** The item open in the panel. */
    selected: string | undefined
}) {
    const client = useQueryClient()
    const [recent, setRecent] = useState<LiveChange[]>([])
    const newest = useRef<number>(undefined)
    const [open, setOpen] = useState(selected)
    if (open !== selected) {
        setOpen(selected)
        setRecent((old) => old.filter((one) => one.itemId !== open && one.itemId !== selected))
    }
    /** Asks for the changes since the newest known one. The first time it only learns which that is. */
    const catchUp = useCallback(async () => {
        try {
            const answer = await client.fetchQuery(
                recentChangesOptions(workspace, projectKey, newest.current),
            )
            newest.current = Math.max(newest.current ?? 0, answer.newest)
            setRecent((old) => [
                ...old,
                ...answer.changes.filter((change) => !old.some((known) => known.id === change.id)),
            ])
        } catch {
            // The dots are an extra. The next change asks again from the same place.
        }
    }, [client, workspace, projectKey])
    useEffect(() => {
        if (connected) void catchUp()
        return () => {
            newest.current = undefined
        }
    }, [connected, catchUp])
    const drop = useCallback(
        (gone: (change: LiveChange) => boolean) =>
            setRecent((old) => (old.some(gone) ? old.filter((one) => !gone(one)) : old)),
        [],
    )
    return { recent, catchUp, drop }
}

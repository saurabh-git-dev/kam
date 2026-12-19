import { useCallback, useEffect, useLayoutEffect, useMemo, useRef } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { liveChangesOptions } from "../../shared/api/hooks/inbox"
import { projectChangesOptions, projectsApi } from "../../shared/api/hooks/projects"
import {
    chimeAt,
    liveDefaults,
    playChime,
    unreadByItem,
    type LiveChange,
    type LiveSettings,
} from "./liveChanges"

const chimeKey = "kam.lastChime"

export function useLiveSettings(workspace: string) {
    return useQuery({
        ...liveChangesOptions(workspace),
        select: (answer): LiveSettings => answer,
        staleTime: Infinity,
    })
}

/**
 * What other people changed on this board that the person hasn't opened or read yet: cards stay highlighted until
 * then, and an optional chime tells of new ones. Reading anywhere (another tab, browser or device) clears them here
 * too, through the read stream of the workspace frame. A hidden tab asks again only when the chime is on.
 */
export function useLiveChanges({
    workspace,
    projectKey,
    connected,
}: {
    workspace: string
    projectKey: string
    connected: boolean
}) {
    const settings = useLiveSettings(workspace).data ?? liveDefaults
    const live = useRef(settings)
    useLayoutEffect(() => {
        live.current = settings
    })
    const client = useQueryClient()
    const options = useMemo(
        () => projectChangesOptions(workspace, projectKey),
        [workspace, projectKey],
    )
    const key = options.queryKey
    const unread = useQuery({
        ...options,
        select: (changes): LiveChange[] => changes,
        enabled: connected && (settings.showOnBoard || settings.sound),
    })
    const dirty = useRef(false)

    // A chime for changes newer than any seen before on this board, at most once per chosen interval, across tabs.
    const known = useRef<number | null>(null)
    const chime = useRef({ timer: 0, since: 0 })
    useEffect(() => {
        const changes = unread.data
        if (!changes) return
        const newest = Math.max(0, ...changes.map((change) => change.id))
        const before = known.current
        known.current = Math.max(before ?? 0, newest)
        if (before === null || newest <= before || !live.current.sound || chime.current.timer)
            return
        const now = Date.now()
        chime.current.since = now
        const play = () => {
            chime.current.timer = 0
            // Another tab may have played it meanwhile, for these changes too.
            if ((Number(localStorage.getItem(chimeKey)) || 0) >= chime.current.since) return
            localStorage.setItem(chimeKey, String(Date.now()))
            playChime()
        }
        const wait =
            chimeAt(now, Number(localStorage.getItem(chimeKey)) || 0, live.current.soundMinutes) -
            now
        if (wait <= 0) play()
        else chime.current.timer = window.setTimeout(play, wait)
    }, [unread.data])
    useEffect(() => () => window.clearTimeout(chime.current.timer), [])

    useEffect(() => {
        const back = () => {
            if (document.visibilityState !== "visible" || !dirty.current) return
            dirty.current = false
            void client.invalidateQueries({ queryKey: key })
        }
        document.addEventListener("visibilitychange", back)
        return () => document.removeEventListener("visibilitychange", back)
    }, [client, key])

    /** Called on every change the board hears about. */
    const changed = useCallback(() => {
        if (document.visibilityState === "hidden" && !live.current.sound) {
            dirty.current = true
            return
        }
        void client.invalidateQueries({ queryKey: key })
    }, [client, key])

    /** Records changes the person opened ("item") or read one by one ("read"), and stops showing them at once. */
    const markRead = useCallback(
        (ids: number[], place: "item" | "read") => {
            if (ids.length === 0) return
            client.setQueryData<LiveChange[]>(key, (old) =>
                old?.filter((change) => !ids.includes(change.id)),
            )
            void projectsApi
                .seeChanges({ key: projectKey, body: { ids, place } })
                .catch(() => client.invalidateQueries({ queryKey: key }))
        },
        [client, key, projectKey],
    )

    const changes = useMemo(
        () => (settings.showOnBoard ? (unread.data ?? []) : []),
        [settings.showOnBoard, unread.data],
    )
    const highlights = useMemo(() => unreadByItem(changes), [changes])
    return {
        changes,
        highlights,
        markRead,
        changed,
        refresh: () => client.invalidateQueries({ queryKey: key }),
    }
}

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { inboxKeys, liveChangesOptions } from "../../shared/api/hooks/inbox"
import {
    projectChangesOptions,
    projectKeys,
    seeChangesOptions,
} from "../../shared/api/hooks/projects"
import { useAction } from "../../shared/api/useAction"
import { useRecentChanges } from "./hooks/useRecentChanges"
import {
    changeKey,
    chimeAt,
    liveDefaults,
    onBoard,
    playChime,
    unreadByItem,
    type LiveChange,
    type LiveSettings,
    type Unread,
} from "./liveChanges"

const chimeKey = "kam.lastChime"
const none: LiveChange[] = []

export function useLiveSettings(workspace: string) {
    return useQuery({
        ...liveChangesOptions(workspace),
        select: (answer): LiveSettings => answer,
        staleTime: Infinity,
    })
}

function useChime(changes: LiveChange[] | undefined, settings: LiveSettings) {
    const live = useRef(settings)
    useLayoutEffect(() => {
        live.current = settings
    })
    const known = useRef<Set<string>>(undefined)
    const chime = useRef({ timer: 0, since: 0 })
    useEffect(() => {
        if (!changes) return
        const before = known.current
        const keys = changes.map(changeKey)
        known.current = new Set([...(before ?? []), ...keys])
        if (
            !before ||
            keys.every((key) => before.has(key)) ||
            !live.current.sound ||
            chime.current.timer
        )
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
    }, [changes])
    useEffect(() => () => window.clearTimeout(chime.current.timer), [])
}

/**
 * What an open board tells of other people's changes. The person's unread notifications, the same entries as in the
 * inbox, highlight their cards until they are read, here or anywhere else, and may chime. Any other change that
 * arrives while the board is open is only a dot that goes by itself.
 */
export function useLiveChanges({
    workspace,
    projectKey,
    connected,
    selected,
}: {
    workspace: string
    projectKey: string
    connected: boolean
    selected: string | undefined
}) {
    const settings = useLiveSettings(workspace).data ?? liveDefaults
    const { showOnBoard: shown, sound } = settings
    const client = useQueryClient()
    const { queryKey: key, ...options } = useMemo(
        () => projectChangesOptions(workspace, projectKey),
        [workspace, projectKey],
    )
    const { data: loaded, isPending: pending } = useQuery({
        ...options,
        queryKey: key,
        enabled: connected,
        // A hidden tab hears no notifications, but may still chime for them.
        refetchInterval: sound ? 30_000 : false,
        refetchIntervalInBackground: true,
    })
    const unread: LiveChange[] = loaded ?? none
    const marked = useMemo(() => unread.filter(onBoard), [unread])
    useChime(loaded && marked, settings)
    const { recent, catchUp, drop } = useRecentChanges({
        workspace,
        projectKey,
        connected,
        selected,
    })
    // What became a notification is no dot any more, also not once it is read.
    const [told, setTold] = useState(marked)
    if (told !== marked) {
        setTold(marked)
        drop((one) => one.itemId !== selected && marked.some((each) => each.itemId === one.itemId))
    }

    const refresh = useCallback(async () => {
        await Promise.all([
            client.invalidateQueries({ queryKey: projectKeys.unread(workspace) }),
            client.invalidateQueries({ queryKey: inboxKeys.inbox(workspace) }),
        ])
        await catchUp()
    }, [client, workspace, catchUp])
    const dirty = useRef(false)
    useEffect(() => {
        const back = () => {
            if (document.visibilityState !== "visible" || !dirty.current) return
            dirty.current = false
            void refresh()
        }
        document.addEventListener("visibilitychange", back)
        return () => document.removeEventListener("visibilitychange", back)
    }, [refresh])
    /** Called on every change the board hears about. A hidden tab asks at once only when the chime is on. */
    const changed = useCallback(() => {
        if (document.visibilityState === "hidden" && !sound) dirty.current = true
        else void refresh()
    }, [refresh, sound])

    const see = useAction(
        {
            ...seeChangesOptions(projectKey),
            // They stop showing at once. An answer still on its way would bring them back.
            onMutate: async ({ ids }) => {
                await client.cancelQueries({ queryKey: key })
                const rest = (one: LiveChange) => !ids.includes(one.id)
                client.setQueryData<LiveChange[]>(key, (old) => old?.filter(rest))
                drop((one) => !rest(one))
            },
            onError: () => client.invalidateQueries({ queryKey: key }),
        },
        [projectKeys.unread(workspace), inboxKeys.inbox(workspace)],
    )
    const { mutate } = see
    const markRead = useCallback(
        (changes: LiveChange[]) => {
            if (changes.length) mutate({ ids: changes.map((change) => change.id) })
        },
        [mutate],
    )

    const highlights = useMemo(() => unreadByItem(shown ? marked : none), [shown, marked])
    const dots = useMemo((): Map<string, Unread> => {
        const quiet = (one: LiveChange) => one.itemId !== selected && !highlights.has(one.itemId)
        return unreadByItem(shown ? recent.filter(quiet) : none)
    }, [shown, recent, selected, highlights])
    const open = useMemo(() => {
        const mine = unread.filter((one) => one.itemId === selected)
        const more = recent.filter(
            (one) => one.itemId === selected && !mine.some((each) => each.id === one.id),
        )
        return [...mine, ...more].toSorted((a, b) => a.id - b.id)
    }, [unread, recent, selected])
    return {
        shown,
        highlights,
        dots,
        /** Every unread notification about this project, also while the board shows none, reactions too. */
        unread,
        pending,
        open,
        markRead,
        readError: see.error,
        changed,
        forget: useCallback((item: string) => drop((one) => one.itemId === item), [drop]),
    }
}

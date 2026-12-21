import { useEffect, useRef, useState, type RefObject } from "react"
import { inboxKeys } from "../../../shared/api/hooks/inbox"
import { viewItemOptions } from "../../../shared/api/hooks/items"
import { projectKeys } from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"
import { changeKey, type LiveChange } from "../../board/liveChanges"
import type { ItemTab } from "../components/ItemPanel/context"
import { changeReadFor, readByNow, readOnScreen } from "../engagement"
import { useEngagement } from "../useEngagement"

/** How often the comments on screen are looked at, while there are unread ones. */
const lookEvery = 250

/** Comments, and reactions to the person's own ones, are read where they are written. */
const inComments = (change: LiveChange) => change.field === "comment"

/**
 * What the person has seen of an open item. Opening it reads its changes, but not its comments: each is read once it
 * was on screen in the Comments tab for a second. A change that comes while the item is open is read after two. All of
 * it only while the person uses the page. What is still unread is told in a notice, unless `quiet`.
 */
export function useItemPanelReads({
    opened,
    at,
    workspace,
    current,
    unread,
    quiet,
    markRead,
    feed,
}: {
    opened: boolean
    at: { key: string; item: string }
    workspace: string
    current: ItemTab
    unread: LiveChange[]
    quiet?: boolean
    markRead?: (changes: LiveChange[], place: "item" | "read") => void
    feed: RefObject<HTMLDivElement | null>
}) {
    const engaged = useEngagement()
    // Until the opening is recorded, what was there before is on its way out and is not told.
    const [viewed, setViewed] = useState(false)
    const view = useAction(
        { ...viewItemOptions(at), onError: () => setViewed(true) },
        [projectKeys.unread(workspace), inboxKeys.inbox(workspace)],
        () => setViewed(true),
    )
    const { mutate } = view
    useEffect(() => {
        if (opened) mutate()
    }, [opened, mutate])

    const comments = unread.filter(inComments)
    const others = viewed ? unread.filter((change) => !inComments(change)) : []
    // Each is sent once: one that could not be marked would otherwise be sent again every second.
    const sent = useRef(new Set<string>())
    const mark = useRef((_: LiveChange[], _place: "item" | "read") => {})
    useEffect(() => {
        mark.current = (changes, place) => {
            const fresh = changes.filter((change) => !sent.current.has(changeKey(change)))
            for (const change of fresh) sent.current.add(changeKey(change))
            if (fresh.length) markRead?.(fresh, place)
        }
    })

    const latest = useRef({ comments, others })
    useEffect(() => {
        latest.current = { comments, others }
    })
    const othersKey = others.map(changeKey).join()
    useEffect(() => {
        if (!engaged || !opened || !othersKey) return
        const timer = window.setTimeout(
            () => mark.current(latest.current.others, "item"),
            changeReadFor,
        )
        return () => window.clearTimeout(timer)
    }, [engaged, opened, othersKey])

    const reading = engaged && opened && current === "Comments" && comments.length > 0
    useEffect(() => {
        if (!reading) return
        const shown = new Map<number, number>()
        const timer = window.setInterval(() => {
            const area = feed.current?.getBoundingClientRect()
            if (!area) return
            const waiting = latest.current.comments
            const onScreen = waiting.flatMap(({ id }) => {
                const line = document.getElementById("comment-" + id)?.getBoundingClientRect()
                return line && readOnScreen(line.top, line.bottom, area.top, area.bottom)
                    ? [id]
                    : []
            })
            const read = readByNow(shown, onScreen, lookEvery)
            mark.current(
                waiting.filter((change) => read.includes(change.id)),
                "read",
            )
        }, lookEvery)
        return () => window.clearInterval(timer)
    }, [reading, feed])

    const [dismissed, setDismissed] = useState<string[]>([])
    const notices = quiet
        ? []
        : unread.filter(
              (change) =>
                  (inComments(change) || others.includes(change)) &&
                  !dismissed.includes(changeKey(change)),
          )
    // A new comment comes before a reaction to an old one.
    const written = comments.filter((change) => !change.reaction)
    const first = Math.min(...(written.length ? written : comments).map((change) => change.id))
    return {
        unreadComments: comments.map((change) => change.id),
        /** The comment to show first, or 0. */
        firstUnread: comments.length ? first : 0,
        notices,
        dismiss: () => setDismissed((old) => [...old, ...notices.map(changeKey)]),
        /** Reads the told changes at once, except comments, which are read where they are written. */
        readNotices: () =>
            mark.current(
                notices.filter((change) => !inComments(change)),
                "item",
            ),
        error: view.error,
    }
}

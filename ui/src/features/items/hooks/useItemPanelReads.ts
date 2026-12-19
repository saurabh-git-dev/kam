import { useQueryClient } from "@tanstack/react-query"
import { useEffect, useState, type RefObject } from "react"
import { itemsApi } from "../../../shared/api/hooks/items"
import type { LiveChange } from "../../board/liveChanges"
import { commentsRead, isEngaged, isOwnScroll, readOnScreen } from "../engagement"
import { useEngagement } from "../useEngagement"

/**
 * What the person has seen of an open item. Opening it marks its changes as seen, so they leave the inbox. Changes that
 * come while it is open count as read once the person uses it; comments are read one by one, on screen or pointed at.
 */
export function useItemPanelReads({
    opened,
    at,
    workspace,
    unread,
    markRead,
    onViewed,
    feed,
}: {
    opened: boolean
    at: { key: string; item: string }
    workspace: string
    unread: LiveChange[]
    markRead?: (ids: number[], place: "item" | "read") => void
    onViewed?: () => void
    feed: RefObject<HTMLDivElement | null>
}) {
    const client = useQueryClient()
    const url = at.key + "/" + at.item
    useEffect(() => {
        if (opened)
            void itemsApi
                .viewItem(at)
                .then(() => {
                    onViewed?.()
                    return client.invalidateQueries({ queryKey: ["inbox", workspace] })
                })
                .catch(() => {})
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [opened, url, client, workspace])
    const { engaged, lastInput } = useEngagement()
    const unreadComments = unread
        .filter((change) => change.field === "comment")
        .map((change) => change.id)
    const unreadOther = unread
        .filter((change) => change.field !== "comment")
        .map((change) => change.id)
    const otherKey = unreadOther.join()
    useEffect(() => {
        if (engaged && opened && unreadOther.length) markRead?.(unreadOther, "item")
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [engaged, opened, otherKey])
    // Each change is told once in the bar at the top, until the person opens or dismisses it.
    const [notices, setNotices] = useState<LiveChange[]>([])
    const [told, setTold] = useState("")
    const unreadKey = unread.map((change) => change.id).join()
    if (unreadKey !== told) {
        setTold(unreadKey)
        if (unread.length)
            setNotices((old) => [
                ...old,
                ...unread.filter((change) => !old.some((known) => known.id === change.id)),
            ])
    }
    function readComments(hovered?: number) {
        if (!markRead || unreadComments.length === 0) return
        const area = feed.current
        const now = Date.now()
        let onScreen: number[] = []
        if (hovered === undefined && area) {
            const box = area.getBoundingClientRect()
            onScreen = unreadComments.filter((one) => {
                const rect = document.getElementById("comment-" + one)?.getBoundingClientRect()
                return !!rect && readOnScreen(rect.top, rect.bottom, box.top, box.bottom)
            })
        }
        const ids = commentsRead({
            unread: unreadComments,
            hovered,
            onScreen,
            // Pointing at a comment is using the page.
            engaged:
                hovered !== undefined
                    ? document.hasFocus()
                    : isEngaged(
                          now,
                          lastInput.current,
                          document.hasFocus(),
                          document.visibilityState === "visible",
                      ),
            ownScroll: isOwnScroll(now, lastInput.current),
        })
        markRead(ids, "read")
    }
    return { unreadComments, readComments, notices, setNotices }
}

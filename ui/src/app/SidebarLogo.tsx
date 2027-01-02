import type { CharacterHandle } from "@kam/ui/kam-character"
import { useCallback, useEffect, useRef } from "react"
import { useFeatures } from "../shared/api/hooks/features"
import { AppMark } from "../shared/components/AppMark"
import { watchFavicon } from "../shared/lively/favicon"
import { followPointer } from "../shared/lively/follow"
import { LivelyMark, useReaction } from "../shared/lively/LivelyMark"
import { rememberOwnLogo } from "../shared/lively/ownLogo"

const lastVisitKey = "kam.lastVisit"
const weekMs = 7 * 24 * 3600_000

/**
 * The logo at the top of the sidebar and of the rail. A workspace's own logo stays a picture; kam's mark keeps its
 * flat body and only its eyes follow the pointer. It glances toward Inbox when a new entry lands while kam is open,
 * adjusts its eyes when the theme changes, and lifts an arm on the first visit after a week away.
 */
export function SidebarLogo({ unread }: { unread: number }) {
    const features = useFeatures().data
    const own = features?.ownLogo
    useEffect(() => {
        if (own !== undefined) rememberOwnLogo(own)
    }, [own])
    if (!features || own) return <AppMark size={22} className="shrink-0 rounded-sm" />
    return <WatchingMark unread={unread} />
}

function WatchingMark({ unread }: { unread: number }) {
    const { handleRef, play } = useReaction()
    const seen = useRef(unread)
    useEffect(watchFavicon, [])
    useEffect(() => {
        if (unread > seen.current) void play("inbox", "glance")
        seen.current = unread
    }, [unread, play])
    useEffect(() => {
        const root = document.documentElement
        let dark = root.classList.contains("dark")
        const watch = new MutationObserver(() => {
            if (dark === root.classList.contains("dark")) return
            dark = !dark
            void play("theme", dark ? "widen" : "squint")
        })
        watch.observe(root, { attributes: true, attributeFilter: ["class"] })
        return () => watch.disconnect()
    }, [play])
    const ready = useCallback(
        (character: CharacterHandle) => {
            if (awayForAWeek()) requestAnimationFrame(() => void play("welcome", "welcome"))
            return followPointer(character)
        },
        [play],
    )
    return <LivelyMark size={22} flat idle handleRef={handleRef} onReady={ready} />
}

/** Whether this is the first visit after a week or more away; notes today's visit either way. */
function awayForAWeek() {
    try {
        const last = Number(localStorage.getItem(lastVisitKey))
        localStorage.setItem(lastVisitKey, String(Date.now()))
        return last > 0 && Date.now() - last >= weekMs
    } catch {
        return false
    }
}

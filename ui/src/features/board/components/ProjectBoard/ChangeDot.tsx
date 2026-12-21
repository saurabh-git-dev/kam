import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { useEffect, useRef, useState } from "react"
import { agoText } from "../../../../shared/lib/dates"
import type { Item } from "../../../items/boardDisplay"
import { describeChange, type Unread } from "../../liveChanges"
import { useBoard } from "../../hooks/useBoardContext"

/** How long a dot stays in front of the person. */
const dotFor = 30_000
const fadeFor = 500

/**
 * A still dot after the key of an item that someone else changed since the board was loaded, when it is no
 * notification. It goes 30 seconds after the person could see it, or when they open the item.
 */
export function ChangeDot({ item }: { item: Item }) {
    const { dots, forget } = useBoard().live
    const change = dots.get(item.id)
    if (!change) return null
    return <Dot key={change.latest.id} change={change} gone={() => forget(item.id)} />
}

function Dot({ change: { count, latest }, gone }: { change: Unread; gone: () => void }) {
    const dot = useRef<HTMLSpanElement>(null)
    const [fading, setFading] = useState(false)
    const done = useRef(gone)
    useEffect(() => {
        done.current = gone
    })
    // Only the time on screen in a tab in front counts.
    useEffect(() => {
        let left = dotFor
        let since = 0
        let timer = 0
        let onScreen = typeof IntersectionObserver === "undefined"
        const update = () => {
            const counts = onScreen && document.visibilityState === "visible"
            if (counts && !since) {
                since = Date.now()
                timer = window.setTimeout(() => {
                    setFading(true)
                    timer = window.setTimeout(() => done.current(), fadeFor)
                }, left)
            } else if (!counts && since) {
                window.clearTimeout(timer)
                left = Math.max(0, left - (Date.now() - since))
                since = 0
            }
        }
        const watch = onScreen
            ? undefined
            : new IntersectionObserver((entries) => {
                  onScreen = entries[entries.length - 1].isIntersecting
                  update()
              })
        if (dot.current) watch?.observe(dot.current)
        document.addEventListener("visibilitychange", update)
        update()
        return () => {
            watch?.disconnect()
            document.removeEventListener("visibilitychange", update)
            window.clearTimeout(timer)
        }
    }, [])
    const text =
        describeChange(latest) +
        (count > 1 ? " and " + (count - 1) + " more" : "") +
        ", " +
        agoText(latest.at)
    return (
        <Tooltip delay={250}>
            <TooltipTrigger
                render={
                    <span
                        ref={dot}
                        role="img"
                        aria-label={text}
                        className={
                            "inline-block size-1.75 shrink-0 rounded-full bg-primary align-middle transition-opacity duration-500 motion-reduce:transition-none" +
                            (fading ? " opacity-0" : "")
                        }
                    />
                }
            />
            <TooltipContent>{text}</TooltipContent>
        </Tooltip>
    )
}

import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { TargetCard } from "./Cards"
import { read, type Target } from "./target"

type Shown = { link: HTMLAnchorElement; target: Target; x: number }

const inCard = (target: EventTarget | null) =>
    target instanceof Element && !!target.closest("[data-link-preview]")

/** The preview of one link, under it or above it, in the top layer. */
function Card({ shown, stay, leave }: { shown: Shown; stay: () => void; leave: () => void }) {
    const card = useRef<HTMLDivElement>(null)
    // The top layer keeps the card above the item panel, which would cut it off.
    useLayoutEffect(() => {
        const el = card.current!
        if (!el.matches(":popover-open")) el.showPopover()
        const place = () => {
            // A link can wrap over lines, so use the line nearest the pointer.
            const line = shown.link.getBoundingClientRect()
            const below = line.bottom + 8
            const fits =
                below + el.offsetHeight < innerHeight - 8 || line.top < el.offsetHeight + 16
            el.style.top = Math.max(8, fits ? below : line.top - el.offsetHeight - 8) + "px"
            const right = document.documentElement.clientWidth - el.offsetWidth - 8
            el.style.left = Math.max(8, Math.min(shown.x - 24, right)) + "px"
        }
        place()
        const watch = new ResizeObserver(place)
        watch.observe(el)
        return () => watch.disconnect()
    }, [shown])
    return (
        <div
            ref={card}
            popover="manual"
            role="tooltip"
            data-link-preview
            className="fixed inset-auto m-0 max-h-[calc(100dvh-16px)] w-[min(320px,calc(100vw-16px))] gap-2 rounded-[10px] border border-line bg-popover px-3.5 py-3 text-xs/[1.45] wrap-anywhere text-popover-foreground shadow-[0_10px_32px_#0003] open:grid [&>strong]:text-sm"
            onPointerEnter={stay}
            onPointerLeave={leave}
        >
            <TargetCard target={shown.target} />
        </div>
    )
}

/** Previews of links in written text, on hover or keyboard focus. One listener covers every text, wherever it is shown. */
export function LinkPreviews() {
    const [shown, setShown] = useState<Shown | null>(null)
    const timer = useRef(0)
    const current = useRef<HTMLAnchorElement | null>(null)
    const later = (action: () => void, wait: number) => {
        clearTimeout(timer.current)
        timer.current = window.setTimeout(action, wait)
    }
    const hide = () => {
        clearTimeout(timer.current)
        current.current = null
        setShown(null)
    }
    useEffect(() => {
        const open = (link: HTMLAnchorElement, x: number) => {
            if (link === current.current) return clearTimeout(timer.current)
            const target = read(link)
            if (!target) return
            later(() => {
                if (!link.isConnected) return
                current.current = link
                setShown({ link, target, x })
            }, 450)
        }
        const linkOf = (event: Event) =>
            event.target instanceof Element
                ? event.target.closest<HTMLAnchorElement>("a[href]")
                : null
        const over = (event: PointerEvent) => {
            const link = event.pointerType === "mouse" && linkOf(event)
            if (link) open(link, event.clientX)
            else if (!inCard(event.target)) later(hide, 200)
        }
        const out = (event: PointerEvent) => {
            const link = linkOf(event)
            if (
                link &&
                !(event.relatedTarget instanceof Node && link.contains(event.relatedTarget))
            )
                later(hide, 200)
        }
        const focus = (event: FocusEvent) => {
            const link = linkOf(event)
            if (link?.matches(":focus-visible")) open(link, link.getBoundingClientRect().left + 24)
        }
        const scroll = (event: Event) => {
            if (!inCard(event.target)) hide()
        }
        document.addEventListener("pointerover", over)
        document.addEventListener("pointerout", out)
        document.addEventListener("focusin", focus)
        document.addEventListener("focusout", hide)
        document.addEventListener("pointerdown", hide)
        document.addEventListener("keydown", hide)
        document.addEventListener("scroll", scroll, true)
        return () => {
            clearTimeout(timer.current)
            document.removeEventListener("pointerover", over)
            document.removeEventListener("pointerout", out)
            document.removeEventListener("focusin", focus)
            document.removeEventListener("focusout", hide)
            document.removeEventListener("pointerdown", hide)
            document.removeEventListener("keydown", hide)
            document.removeEventListener("scroll", scroll, true)
        }
    }, [])
    return (
        shown && (
            <Card
                key={shown.link.href}
                shown={shown}
                stay={() => clearTimeout(timer.current)}
                leave={() => later(hide, 200)}
            />
        )
    )
}

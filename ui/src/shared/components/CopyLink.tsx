import { Button, Tooltip, TooltipContent, TooltipTrigger, buttonVariants } from "@kam/ui"
import type { ReactElement } from "react"
import { useLocation } from "@tanstack/react-router"
import { Check, Copy, Link2 } from "@kam/ui/icons"
import { Copied, useCopied } from "./Loading"
import { copy } from "../lib/copy"

export function useHash() {
    return useLocation({
        select: (location) => {
            try {
                return decodeURIComponent(location.hash.replace(/^#/, ""))
            } catch {
                return ""
            }
        },
    })
}

/** The comment a wiki link names: #comment:12. Parts of a page never have a colon in their name. */
export const commentInHash = (hash: string) =>
    Number(/^comment:(\d+)$/.exec(hash)?.[1]) || undefined

/** Brings something into view and keeps it there while the page loads. `area` holds everything above it. */
function follow(area: HTMLElement, show: () => void) {
    show()
    // Pictures and files above it load later and push it away. Follow until the person moves, at most a few seconds.
    const stop = new AbortController()
    const sizes = new ResizeObserver(show)
    for (const part of [area, ...area.children]) sizes.observe(part)
    stop.signal.addEventListener("abort", () => sizes.disconnect())
    for (const event of ["wheel", "pointerdown", "keydown", "touchstart"])
        window.addEventListener(event, () => stop.abort(), {
            signal: stop.signal,
            capture: true,
            passive: true,
        })
    setTimeout(() => stop.abort(), 4000)
    return () => stop.abort()
}

/** Brings the place a link points to into view, and marks it for a moment. */
export function showLinked(node: HTMLElement, area: HTMLElement) {
    follow(area, () => node.scrollIntoView({ block: "center" }))
    markLinked(node)
}

/** Marks the place a link points to for a moment. */
export function markLinked(node: HTMLElement) {
    const color = "color-mix(in srgb, var(--k-primary) 24%, transparent)"
    // Around cells the edges would overlap.
    const edge = node instanceof HTMLTableRowElement ? "0 0 0 0 " : "0 0 0 4px "
    const marked = { backgroundColor: color, boxShadow: edge + color }
    // Cells of a table can have a colour of their own, which would cover the one of their row.
    for (const part of node instanceof HTMLTableRowElement ? node.cells : [node])
        part.animate(
            [
                marked,
                { ...marked, offset: 0.5 },
                { backgroundColor: "transparent", boxShadow: edge + "transparent" },
            ],
            3000,
        )
}

export function CopyLink({
    label,
    title = label,
    link,
    size = 14,
}: {
    label: string
    title?: string
    link: () => string
    size?: number
}) {
    const [copied, setCopied] = useCopied()
    return (
        <Tip title={title}>
            <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                aria-label={label}
                onClick={async () => {
                    const url = link()
                    try {
                        await copy(url)
                        setCopied()
                    } catch {
                        window.prompt("Copy this link", url)
                    }
                }}
            >
                {copied ? <Check size={size} aria-hidden /> : <Link2 size={size} aria-hidden />}
                <Copied show={copied} text="Link copied" />
            </Button>
        </Tip>
    )
}

export function CopyText({
    label,
    title = label,
    text,
    done = "Copied",
    size = 14,
    className = buttonVariants({ variant: "ghost", size: "icon-sm" }),
    disabled,
}: {
    label: string
    title?: string
    text: () => string | Promise<string>
    done?: string
    size?: number
    className?: string
    disabled?: boolean
}) {
    const [copied, setCopied] = useCopied()
    const [failed, setFailed] = useCopied()
    return (
        <Tip title={title}>
            <button
                type="button"
                className={className + " relative"}
                aria-label={label}
                disabled={disabled}
                onClick={async () => {
                    try {
                        await copy(await text())
                        setCopied()
                    } catch {
                        setFailed()
                    }
                }}
            >
                {copied ? <Check size={size} aria-hidden /> : <Copy size={size} aria-hidden />}
                <Copied
                    show={copied || failed}
                    text={copied ? done : "The browser did not allow copying"}
                />
            </button>
        </Tip>
    )
}

/** kam's tooltip on a button, in place of the browser's own title. */
function Tip({ title, children }: { title: string; children: ReactElement }) {
    return (
        <Tooltip>
            <TooltipTrigger render={children} />
            <TooltipContent>{title}</TooltipContent>
        </Tooltip>
    )
}

import { useLayoutEffect, useRef, useState, type PointerEvent, type ReactNode } from "react"
import { useLocation } from "@tanstack/react-router"
import { commentInHash, CopyLink, showLinked, useHash } from "../../shared/components/linked"
import { SelectionTools } from "./SelectionTools"

// What can have a link: headings, paragraphs, code, files, and each entry of a list, row of a table and part of a quote.
const block =
    ".kam-prose > *, .kam-prose li, .kam-prose tr, .kam-prose :is(blockquote, .callout, .fold) > *"
// These only hold others, or have nothing to point at.
const holder = "ul, ol, hr, details, blockquote, .callout, .tableWrapper"

const blocksOf = (root: HTMLElement) =>
    [...root.querySelectorAll<HTMLElement>(block)].filter(
        (node) => !node.matches(holder) && textOf(node),
    )

/** The text of a block itself, without the entries under it or anything that loads later. */
function textOf(node: HTMLElement) {
    if (node.dataset.text !== undefined) return node.dataset.text.trim()
    const copy = node.cloneNode(true) as HTMLElement
    // A drawn formula or diagram holds its text more than once, or not at all.
    for (const drawn of copy.querySelectorAll<HTMLElement>("[data-text]"))
        drawn.replaceWith(" " + drawn.dataset.text + " ")
    for (const file of copy.querySelectorAll<HTMLElement>("[data-file]"))
        file.replaceWith(" " + (file.dataset.name || "file") + " ")
    copy.querySelectorAll("ul, ol, .item-reference span, .code-block > :not(pre)").forEach((one) =>
        one.remove(),
    )
    // Without a space, words on both sides of a line or a cell would become one.
    copy.querySelectorAll("br, p, div, th, td").forEach((one) => one.after(" "))
    return copy.textContent?.trim() ?? ""
}

const wordsOf = (node: HTMLElement) =>
    textOf(node)
        .toLowerCase()
        .match(/[\p{L}\p{N}]+/gu)
        ?.slice(0, 8) ?? []

/** The middle of the first line, also when a checkbox, padding or a picture comes first. */
function firstLine(node: HTMLElement) {
    const texts = document.createTreeWalker(node, NodeFilter.SHOW_TEXT)
    while (texts.nextNode()) {
        if (!texts.currentNode.textContent?.trim()) continue
        const range = document.createRange()
        range.selectNodeContents(texts.currentNode)
        const line = range.getClientRects()[0]
        if (line) return line.top + line.height / 2
    }
    return node.getBoundingClientRect().top + 14
}

// Markdown has no place for an ID, so a link holds the first words of the block: #before-you-install, or
// #before-you-install~2 for the second one that starts this way.
function namesOf(blocks: HTMLElement[]) {
    const seen = new Map<string, number>()
    return blocks.map((node) => {
        const name = wordsOf(node).join("-").slice(0, 100) || "part"
        const count = (seen.get(name) ?? 0) + 1
        seen.set(name, count)
        return count > 1 ? name + "~" + count : name
    })
}

function find(root: HTMLElement, name: string) {
    const blocks = blocksOf(root)
    const exact = namesOf(blocks).indexOf(name)
    if (exact >= 0) return blocks[exact]
    // The text was edited since. The block that shares most of the words is still the right one, if that is at least half.
    const asked = name.replace(/~\d+$/, "").split("-")
    let best: HTMLElement | undefined
    let most = Math.max(1, asked.length / 2 - 0.5)
    for (const node of blocks) {
        const words = new Set(wordsOf(node))
        const shared = asked.filter((word) => words.has(word)).length
        if (shared > most) [best, most] = [node, shared]
    }
    return best
}

/** Shows a link button beside the part of a page under the pointer, and goes to the part named in the address. */
export function WikiBlocks({
    page,
    text,
    children,
}: {
    page: string
    text: string
    children: ReactNode
}) {
    const root = useRef<HTMLDivElement>(null)
    const address = useHash()
    // Older links to comments, which pages no longer have.
    const hash = commentInHash(address) ? "" : address
    // Following the same link again goes there again.
    // oxlint-disable-next-line no-underscore-dangle -- __TSR_key is TanStack Router's key for each visit
    const visit = useLocation({ select: (location) => location.state.__TSR_key })
    const [missing, setMissing] = useState(false)
    const shown = useRef("")
    useLayoutEffect(() => {
        if (shown.current === hash + " " + visit) return
        shown.current = hash + " " + visit
        const target = hash && root.current ? find(root.current, hash) : undefined
        setMissing(!!hash && !target)
        // The part can be in a section that is closed, or in one inside that.
        for (let at = target?.closest("details"); at; at = at.parentElement?.closest("details"))
            at.open = true
        if (target) showLinked(target, root.current!)
    }, [hash, visit, text])
    const [at, setAt] = useState<{ node: HTMLElement; top: number } | null>(null)
    function point(event: PointerEvent) {
        const home = root.current!.getBoundingClientRect()
        if (!(event.target instanceof Element) || event.target.closest(".block-link")) return
        // On the way to the button the pointer crosses the entries around this one. They must not take the button away.
        if (
            at &&
            Math.abs(event.clientY - home.top - at.top) < 14 &&
            event.clientX < at.node.getBoundingClientRect().left
        )
            return
        let node = event.target.closest<HTMLElement>(block)
        // Left of the text, the line beside the pointer counts.
        if (!node || node.matches(holder))
            node =
                [...root.current!.querySelectorAll<HTMLElement>(block)].toReversed().find((one) => {
                    const { top, bottom, left } = one.getBoundingClientRect()
                    return (
                        !one.matches(holder) &&
                        event.clientY >= top &&
                        event.clientY < bottom &&
                        event.clientX < left
                    )
                }) ?? node
        // Between two blocks, the button stays at the last one.
        if (!node || node.matches(holder) || (node === at?.node && event.type !== "pointerdown"))
            return
        setAt(textOf(node) ? { node, top: firstLine(node) - home.top } : null)
    }
    // With the keyboard, the same button goes from part to part.
    function move(step: number) {
        const blocks = blocksOf(root.current!)
        const now = at ? blocks.indexOf(at.node) : 0
        const node = blocks[Math.max(0, Math.min(blocks.length - 1, now + step))]
        if (!node) return
        setAt({ node, top: firstLine(node) - root.current!.getBoundingClientRect().top })
        if (step) node.scrollIntoView({ block: "nearest" })
    }
    function linkTo(node?: HTMLElement) {
        const blocks = blocksOf(root.current!)
        const name = node && namesOf(blocks)[blocks.indexOf(node)]
        return (
            location.origin +
            location.pathname +
            "?page=" +
            page +
            (name ? "#" + encodeURIComponent(name) : "")
        )
    }
    return (
        <div
            ref={root}
            className="relative -ml-6 pl-6 md:-ml-10 md:pl-10"
            onPointerMove={point}
            onPointerDown={(event) => {
                // The button that was used hides when it loses the focus. That has to come before it shows here.
                const used = root.current!.querySelector<HTMLElement>(".block-link :focus")
                if (used && !used.contains(event.target as Node)) used.blur()
                point(event)
            }}
            onPointerLeave={(event) => {
                // A finger leaves when it is lifted. The button stays, so that it can be pressed.
                if (
                    event.pointerType === "mouse" &&
                    !root.current?.querySelector(".block-link:focus-within")
                )
                    setAt(null)
            }}
        >
            {missing && (
                <p role="status" className="mb-4 text-sm text-muted">
                    The part this link points to is no longer on this page.
                </p>
            )}
            {children}
            {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- the links inside take the focus; arrows move between blocks from them */}
            <span
                // Reached with Tab: it shows once it has the focus. A phone has little room beside the text.
                className={
                    "block-link absolute -translate-x-full -translate-y-1/2 pr-0.5 text-muted **:data-[slot=button]:size-5.5" +
                    (at ? "" : " not-focus-within:pointer-events-none not-focus-within:opacity-0")
                }
                style={{ top: at?.top ?? 0 }}
                onFocus={() => !at && move(0)}
                onBlur={() => setAt(null)}
                onKeyDown={(event) => {
                    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return
                    event.preventDefault()
                    move(event.key === "ArrowDown" ? 1 : -1)
                }}
            >
                <CopyLink
                    label={
                        "Copy link to this part" + (at ? ": " + textOf(at.node).slice(0, 60) : "")
                    }
                    title="Copy link to this part. The up and down keys go to other parts."
                    link={() => linkTo(at?.node)}
                />
            </span>
            <SelectionTools
                root={root}
                // The innermost block where the selection starts, or the first one it touches.
                link={(range) => {
                    const blocks = blocksOf(root.current!)
                    return linkTo(
                        blocks.filter((one) => one.contains(range.startContainer)).at(-1) ??
                            blocks.find((one) => range.intersectsNode(one)),
                    )
                }}
            />
        </div>
    )
}

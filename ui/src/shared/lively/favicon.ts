import { markDataURL } from "@kam/ui"
import { livelyNow } from "./coordinator"
import { rememberedOwnLogo } from "./ownLogo"

// The tab's icon swaps to another frame of the mark while the person is away, and back when they return. Only a
// picture changes: nothing runs in the hidden tab. A workspace's own logo is never swapped.

const asleepAfterMs = 10 * 60_000
const unseen = "(1) "
let asleep: ReturnType<typeof setTimeout> | undefined
let swapped = false
let watching = false

const icons = () => [...document.querySelectorAll<HTMLLinkElement>("link[rel~='icon']")]
const allowed = () => livelyNow().on && !rememberedOwnLogo()

const token = (name: string) =>
    getComputedStyle(document.documentElement).getPropertyValue(name).trim()

function show(face: "sleep" | "happy", dot = false) {
    if (!allowed()) return
    const colours = { body: token("--k-mark"), dot: token("--k-mark-dot") }
    const frame = markDataURL({ colours, bold: true, face, dot })
    for (const link of icons()) {
        link.dataset.kept ??= link.href
        link.href = frame
    }
    swapped = true
}

function restore() {
    clearTimeout(asleep)
    if (document.title.startsWith(unseen)) document.title = document.title.slice(unseen.length)
    if (!swapped) return
    for (const link of icons()) {
        if (link.dataset.kept) link.href = link.dataset.kept
        delete link.dataset.kept
    }
    swapped = false
}

function visibilityChanged() {
    if (!document.hidden) return restore()
    asleep = setTimeout(() => show("sleep"), asleepAfterMs)
}

/** Starts the frames for this page: closed eyes after ten minutes in a hidden tab. */
export function watchFavicon() {
    if (watching) return
    watching = true
    document.addEventListener("visibilitychange", visibilityChanged)
}

/** Pilot finished an answer: if the tab is hidden, happy eyes with a dot and "(1)" in the title until they return. */
export function pilotFinishedAway() {
    if (!document.hidden || !allowed()) return
    clearTimeout(asleep)
    show("happy", true)
    if (!document.title.startsWith(unseen)) document.title = unseen + document.title
}

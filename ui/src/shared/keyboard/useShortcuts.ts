import { type RefObject, useEffect, useLayoutEffect, useRef } from "react"
import { chordOf } from "./keys"
import { keysOf } from "./keyMap"
import { shortcutById, type ShortcutId } from "./shortcuts"

// The one keydown listener for shortcuts. Each page binds what its shortcuts do while it is shown; the listener
// matches a press, or a sequence of presses, against the keys each shortcut has now.

type Binding = {
    run: () => void
    /** Only for presses inside this element; others pass it by. Without one, only while no dialog is open. */
    within?: RefObject<HTMLElement | null>
    /** Before anything else on the page hears the key, and no one else does. For pages whose own code eats keys. */
    first?: boolean
}

const bound = new Map<string, Binding[]>()
const sequenceWait = 1000
let pending = ""
let pendingTimer = 0

const typing = (target: EventTarget | null) =>
    target instanceof HTMLElement &&
    (target.isContentEditable || !!target.closest("input,textarea,select"))

const dialogOpen = () =>
    !!document.querySelector("dialog[open], [data-item-sheet], [role=dialog][aria-modal=true]")

function usable(id: string, binding: Binding, event: KeyboardEvent) {
    if (typing(event.target) && !shortcutById(id)?.inFields) return false
    if (binding.within)
        return event.target instanceof Node && !!binding.within.current?.contains(event.target)
    return binding.first || !dialogOpen()
}

/** The binding the keys call, the newest where two pages bind the same shortcut. */
function matching(keys: string, event: KeyboardEvent, first: boolean) {
    for (const [id, list] of bound) {
        if (keysOf(id) !== keys) continue
        const binding = list.findLast((one) => !!one.first === first && usable(id, one, event))
        if (binding) return binding
    }
}

const startsSequence = (keys: string) =>
    [...bound.keys()].some((id) => keysOf(id).startsWith(keys + " "))

function press(first: boolean) {
    return (event: KeyboardEvent) => {
        if (event.isComposing || event.repeat || (!first && event.defaultPrevented)) return
        const chord = chordOf(event)
        if (!chord) return
        const tried = pending ? [pending + " " + chord, chord] : [chord]
        for (const keys of tried) {
            const binding = matching(keys, event, first)
            if (binding) {
                event.preventDefault()
                if (first) event.stopPropagation()
                pending = ""
                binding.run()
                return
            }
        }
        if (first) return
        window.clearTimeout(pendingTimer)
        pending = !typing(event.target) && startsSequence(chord) ? chord : ""
        if (pending) pendingTimer = window.setTimeout(() => (pending = ""), sequenceWait)
    }
}

let listening = false
function listen() {
    if (listening) return
    listening = true
    window.addEventListener("keydown", press(true), true)
    window.addEventListener("keydown", press(false))
}

type Options = Omit<Binding, "run"> & { enabled?: boolean }

/** Binds what shortcuts do while the component is shown. A shortcut left out, or set to undefined, is not bound. */
export function useShortcuts(
    runs: Partial<Record<ShortcutId, (() => void) | undefined>>,
    { enabled = true, within, first }: Options = {},
) {
    const latest = useRef(runs)
    useLayoutEffect(() => {
        latest.current = runs
    })
    const ids = Object.keys(runs)
        .filter((id) => runs[id as ShortcutId])
        .toSorted()
        .join(",")
    useEffect(() => {
        if (!enabled || !ids) return
        listen()
        const added = ids.split(",").map((id) => {
            const binding: Binding = {
                run: () => latest.current[id as ShortcutId]?.(),
                within,
                first,
            }
            bound.set(id, [...(bound.get(id) ?? []), binding])
            return [id, binding] as const
        })
        return () => {
            for (const [id, binding] of added) {
                const left = (bound.get(id) ?? []).filter((one) => one !== binding)
                if (left.length) bound.set(id, left)
                else bound.delete(id)
            }
        }
    }, [enabled, ids, within, first])
}

import { toast } from "@kam/ui"
import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import type { Column } from "../../items/boardDisplay"
import { heldAt, landColumns, movedBetween, places, sameColumns, type Held } from "../movedItems"
import type { Landing } from "./useBoardArrangement"

const flashFor = 1700
// A move the board sees this soon after the person's own change is theirs; later ones are someone else's.
const ownFor = 15000

const cardOf = (id: string) =>
    document.querySelector<HTMLElement>(`[data-item-id="${CSS.escape(id)}"]`)

function scrollTo(id: string) {
    requestAnimationFrame(() => {
        const smooth = !matchMedia("(prefers-reduced-motion: reduce)").matches
        cardOf(id)?.scrollIntoView({
            block: "center",
            inline: "center",
            behavior: smooth ? "smooth" : "auto",
        })
    })
}

/**
 * Keeps an item easy to find when a change moves it to another group: it is followed and flashed, put on top of its
 * group, or held in place until the person moves on. The person's own moves also get a toast with Show.
 */
export function useMovedItems({
    columns,
    landing,
    changedAt,
    droppedRecently,
    itemKey,
}: {
    columns: Column[]
    landing: Landing
    /** When the person's last change was sent. */
    changedAt: number
    droppedRecently: () => boolean
    itemKey: (id: string) => string
}) {
    const [flashing, setFlashing] = useState<ReadonlySet<string>>(new Set())
    const [top, setTop] = useState<ReadonlyMap<string, number>>(new Map())
    const [held, setHeld] = useState<ReadonlyMap<string, Held>>(new Map())
    const before = useRef<{ columns: Column[]; at: Map<string, string[]> }>(null)
    const timer = useRef(0)
    const now = useMemo(() => places(columns), [columns])
    const names = (id: string) =>
        (now.get(id) ?? []).map((columnId) => columns.find((one) => one.id === columnId)?.name)

    const flash = useCallback((ids: string[]) => {
        if (!ids.length) return
        setFlashing(new Set(ids))
        window.clearTimeout(timer.current)
        timer.current = window.setTimeout(() => setFlashing(new Set()), flashFor)
        scrollTo(ids[0])
    }, [])
    const release = useCallback(() => {
        setHeld((current) => {
            if (!current.size) return current
            flash([...current.keys()])
            return new Map()
        })
    }, [flash])
    const show = (id: string) => {
        release()
        flash([id])
    }
    useEffect(() => () => window.clearTimeout(timer.current), [])

    useEffect(() => {
        const was = before.current
        before.current = { columns, at: now }
        if (!was || !sameColumns(was.columns, columns)) return
        const moved = movedBetween(was.at, now)
        if (!moved.length) return
        const own = Date.now() - changedAt < ownFor
        // A dragged card went where the person put it, so it is never held back.
        const hold = own && landing === "hold" && !droppedRecently()
        if (hold)
            setHeld((current) => {
                const next = new Map(current)
                for (const id of moved)
                    if (!next.has(id)) next.set(id, heldAt(id, was.columns, was.at.get(id)!))
                return next
            })
        else {
            if (landing === "top")
                setTop(
                    (current) =>
                        new Map([...current, ...moved.map((id) => [id, Date.now()] as const)]),
                )
            flash(moved)
        }
        if (!own) return
        const first = moved[0]
        const to = names(first).filter(Boolean).join(", ")
        const what = moved.length > 1 ? moved.length + " items" : itemKey(first)
        toast({
            title: hold
                ? what + (moved.length > 1 ? " move" : " moves") + " to " + to + " when you move on"
                : to
                  ? what + " moved to " + to
                  : what + " moved out of this view",
            action: to ? { label: "Show", onAction: () => show(first) } : undefined,
        })
        // Only a new placement is news; the rest is read when it comes.
        // oxlint-disable-next-line react-hooks/exhaustive-deps
    }, [now])

    // A held item lets go once the person moves on: to another item, or a click anywhere else on the board.
    useEffect(() => {
        if (!held.size) return
        const heldCard = (target: EventTarget | null) => {
            const card = (target as Element | null)?.closest?.("[data-item-id]")
            return card ? held.has(card.getAttribute("data-item-id")!) : null
        }
        const onOther = (event: Event) => heldCard(event.target) === false && release()
        const onPress = (event: Event) => {
            const inBoard = (event.target as Element | null)?.closest?.("[data-board-surface]")
            if (inBoard && !heldCard(event.target)) release()
        }
        document.addEventListener("pointerover", onOther)
        document.addEventListener("focusin", onOther)
        document.addEventListener("pointerdown", onPress)
        return () => {
            document.removeEventListener("pointerover", onOther)
            document.removeEventListener("focusin", onOther)
            document.removeEventListener("pointerdown", onPress)
        }
    }, [held, release])

    return {
        columns: useMemo(() => landColumns(columns, { top, held }), [columns, top, held]),
        flashing,
        isHeld: (id: string) => held.has(id),
        /** The groups a held item goes to once the person moves on. */
        heldTo: (id: string) => names(id).filter(Boolean).join(", ") || "nowhere in this view",
        release,
        show,
    }
}

export type MovedItems = ReturnType<typeof useMovedItems>

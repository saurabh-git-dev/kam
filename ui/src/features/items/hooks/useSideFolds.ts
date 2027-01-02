import { useState } from "react"

/** The side sections the person keeps open, in the order they opened them, the last one newest. */
const storeKey = "kam.item-side.open"
/** Open at once, until the person expands them all. */
const most = 2

export type SideSection = { name: string; count: number }

function remembered(): string[] | null {
    try {
        const kept: unknown = JSON.parse(localStorage.getItem(storeKey) ?? "null")
        return Array.isArray(kept) ? kept.filter((one) => typeof one === "string") : null
    } catch {
        // A value kam did not write reads as nothing kept.
        return null
    }
}

function remember(open: string[]) {
    try {
        localStorage.setItem(storeKey, JSON.stringify(open))
    } catch {
        // Full or blocked storage only forgets the choice for the next item.
    }
}

/**
 * Which of an item's side sections are open. By default only the first that has entries, the sub-items when there
 * are any; the person's own choice carries to the next item, for sections that have entries there. At most two are
 * open: opening a third folds the one opened longest ago, until the person expands them all.
 */
export function firstOpen(sections: SideSection[], kept: string[] | null) {
    const filled = sections.filter((one) => one.count > 0).map((one) => one.name)
    const chosen = (kept ?? []).filter((name) => filled.includes(name)).slice(-most)
    if (chosen.length || kept?.length === 0) return chosen
    return filled.slice(0, 1)
}

export function useSideFolds(sections: SideSection[]) {
    const [kept] = useState(remembered)
    // Until the person folds or opens one, the counts that arrive later still choose.
    const [chosen, setOpen] = useState<string[] | null>(null)
    const [all, setAll] = useState(false)
    const open = chosen ?? firstOpen(sections, kept)
    const change = (next: string[]) => {
        setOpen(next)
        remember(next)
    }
    return {
        isOpen: (name: string) => open.includes(name),
        toggle(name: string) {
            if (open.includes(name)) {
                setAll(false)
                change(open.filter((one) => one !== name))
            } else change([...open, name].slice(all ? 0 : -most))
        },
        expanded: all,
        expandAll() {
            setAll(true)
            setOpen(sections.map((one) => one.name))
        },
        foldAll() {
            setAll(false)
            change([])
        },
    }
}

import { useSyncExternalStore } from "react"

/** How the comment editor shows its tools: a button each for the chosen ones, one menu per group, or none. */
export type EditorBarChoice = { layout: "buttons" | "groups" | "off"; shown: string[] }

// Kept in this browser until the person's preferences hold it.
const storageKey = "kam:editor-bar"
const defaultChoice: EditorBarChoice = {
    layout: "buttons",
    shown: ["bold", "italic", "code", "link", "bulletList", "taskList", "mention", "upload"],
}
const listeners = new Set<() => void>()

function read(): EditorBarChoice {
    try {
        const kept = JSON.parse(localStorage.getItem(storageKey) ?? "null")
        return kept && Array.isArray(kept.shown) ? kept : defaultChoice
    } catch {
        // A broken value counts as no choice.
        return defaultChoice
    }
}
let choice = read()

export function setEditorBarChoice(next: EditorBarChoice) {
    choice = next
    localStorage.setItem(storageKey, JSON.stringify(next))
    listeners.forEach((listener) => listener())
}

function subscribe(listener: () => void) {
    listeners.add(listener)
    const stored = (event: StorageEvent) => {
        if (event.key !== storageKey) return
        choice = read()
        listener()
    }
    window.addEventListener("storage", stored)
    return () => {
        listeners.delete(listener)
        window.removeEventListener("storage", stored)
    }
}

export const useEditorBarChoice = () => useSyncExternalStore(subscribe, () => choice)

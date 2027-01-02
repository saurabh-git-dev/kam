import { useSyncExternalStore } from "react"

function watchTheme(change: () => void) {
    const watcher = new MutationObserver(change)
    watcher.observe(document.documentElement, { attributeFilter: ["class"] })
    return () => watcher.disconnect()
}

export const useDark = () =>
    useSyncExternalStore(
        watchTheme,
        () => document.documentElement.classList.contains("dark"),
        () => true,
    )

export type ThemeChoice = "light" | "dark" | "system"

const key = "kam.theme"
const deviceDark = () =>
    typeof matchMedia === "function" ? matchMedia("(prefers-color-scheme: dark)") : undefined

export function themeChoice(): ThemeChoice {
    try {
        const saved = localStorage.getItem(key)
        return saved === "light" || saved === "dark" ? saved : "system"
    } catch {
        return "system"
    }
}

let stopFollowing: (() => void) | undefined
const set = (dark: boolean) => {
    document.documentElement.classList.toggle("dark", dark)
    document.documentElement.dataset.theme = dark ? "dark" : "light"
}

/** Puts the theme on the page. System keeps following the device as it switches. */
export function applyTheme(choice: ThemeChoice) {
    stopFollowing?.()
    stopFollowing = undefined
    const device = deviceDark()
    if (choice !== "system" || !device) return set(choice !== "light")
    set(device.matches)
    const follow = (event: MediaQueryListEvent) => set(event.matches)
    device.addEventListener("change", follow)
    stopFollowing = () => device.removeEventListener("change", follow)
}

export function chooseTheme(choice: ThemeChoice) {
    try {
        if (choice === "system") localStorage.removeItem(key)
        else localStorage.setItem(key, choice)
    } catch {
        // Without storage the choice lasts until the page is closed.
    }
    applyTheme(choice)
}

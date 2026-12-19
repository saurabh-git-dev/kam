import { useSyncExternalStore } from "react"

// The icon the web app shows: the workspace's logo when Root uploaded one, and the product's own otherwise. The server
// answers this address with whichever it is.
const icon = `${import.meta.env.BASE_URL}icon-192.png`

let source = icon
const listeners = new Set<() => void>()

/** Shows the icon again once Root changed the logo, here and in the tab, without loading the page again. */
export async function logoChanged() {
    const answer = await fetch(icon, { cache: "reload" })
    if (!answer.ok) throw new Error("The new logo could not be loaded.")
    if (source !== icon) URL.revokeObjectURL(source)
    source = URL.createObjectURL(await answer.blob())
    for (const link of document.querySelectorAll<HTMLLinkElement>("link[rel~='icon']"))
        link.href = source
    for (const listener of listeners) listener()
}

export function useLogo() {
    return useSyncExternalStore(
        (listener) => {
            listeners.add(listener)
            return () => listeners.delete(listener)
        },
        () => source,
    )
}

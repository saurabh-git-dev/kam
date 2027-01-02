// The density and text size of the page. Kept in the browser too, so the next load starts with them before the
// person's preferences arrive.
import type { Appearance } from "@kam/api"

const key = "kam.appearance"
const textSizes: Record<string, string> = { small: "12px", medium: "13px", large: "14px" }

type Look = Pick<Appearance, "density" | "textSize">

export function storedLook(): Look {
    try {
        const kept: unknown = JSON.parse(localStorage.getItem(key) ?? "{}")
        return kept && typeof kept === "object" ? (kept as Look) : {}
    } catch {
        return {}
    }
}

/** Puts the density on <html> as data-density and the text size on --fs; comfortable and medium are kam's own. */
export function applyLook(look: Look, root = document.documentElement) {
    if (look.density && look.density !== "comfortable") root.dataset.density = look.density
    else delete root.dataset.density
    const size = look.textSize && textSizes[look.textSize]
    if (size && look.textSize !== "medium") root.style.setProperty("--fs", size)
    else root.style.removeProperty("--fs")
    try {
        localStorage.setItem(
            key,
            JSON.stringify({ density: look.density, textSize: look.textSize }),
        )
    } catch {
        // Without storage the look still holds on this page.
    }
}

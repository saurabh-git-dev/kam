// The density, text size and border strength of the page. Kept in the browser too, so the next load starts with them before the
// person's preferences arrive.
import type { Appearance } from "@kam/api"

const key = "kam.appearance"
const textSizes: Record<string, string> = { small: "12px", medium: "13px", large: "14px" }

type Look = Pick<Appearance, "density" | "textSize" | "borders">

export function storedLook(): Look {
    try {
        const kept: unknown = JSON.parse(localStorage.getItem(key) ?? "{}")
        return kept && typeof kept === "object" ? (kept as Look) : {}
    } catch {
        return {}
    }
}

/** Puts the density on <html> as data-density, strong borders as data-borders and the text size on --fs;
 *  comfortable, soft and medium are kam's own. */
export function applyLook(look: Look, root = document.documentElement) {
    if (look.density && look.density !== "comfortable") root.dataset.density = look.density
    else delete root.dataset.density
    if (look.borders === "strong") root.dataset.borders = look.borders
    else delete root.dataset.borders
    const size = look.textSize && textSizes[look.textSize]
    if (size && look.textSize !== "medium") root.style.setProperty("--fs", size)
    else root.style.removeProperty("--fs")
    try {
        localStorage.setItem(
            key,
            JSON.stringify({
                density: look.density,
                textSize: look.textSize,
                borders: look.borders,
            }),
        )
    } catch {
        // Without storage the look still holds on this page.
    }
}

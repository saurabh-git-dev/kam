// Whether the workspace shows a logo of its own instead of kam's mark. The browser keeps the last answer, so pages
// before sign-in, which cannot ask, know it too; until then kam's mark is assumed.

const key = "kam.ownLogo"

export function rememberOwnLogo(own: boolean) {
    try {
        localStorage.setItem(key, own ? "1" : "0")
    } catch {
        // Without storage the pages before sign-in show kam's mark.
    }
}

export function rememberedOwnLogo() {
    try {
        return localStorage.getItem(key) === "1"
    } catch {
        return false
    }
}

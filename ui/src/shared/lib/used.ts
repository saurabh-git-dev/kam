// Notes when the person last clicked, typed or scrolled, for the server. A session that follows its sign-in provider renews
// the provider's session only when the page was used, so a page left open does not keep it alive. Requests that the page makes
// on its own do not count.
let noted = 0

function note() {
    const now = Math.floor(Date.now() / 1000)
    if (now - noted < 30) return
    noted = now
    document.cookie =
        "kam_used=" +
        now +
        "; path=/api; SameSite=Strict" +
        (location.protocol === "https:" ? "; Secure" : "")
}

export function noteUse() {
    for (const kind of ["pointerdown", "keydown", "wheel", "touchstart"])
        window.addEventListener(kind, note, { capture: true, passive: true })
    note()
}

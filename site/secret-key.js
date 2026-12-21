// Makes a KAM_SECRET_KEY in the visitor's browser. The key is only ever on the page: it is not sent, saved or logged, and
// the page's Content-Security-Policy allows no connections.
const line = document.getElementById("key-line")
const said = document.getElementById("key-said")
const renew = document.getElementById("key-new")

function say(text) {
    // Emptied first, so that the same words are read out again.
    said.textContent = ""
    setTimeout(() => (said.textContent = text), 50)
}

function newKey() {
    // Only the browser's secure random numbers will do. Without them there is no key.
    if (!globalThis.crypto?.getRandomValues) throw new Error("no secure random numbers")
    const bytes = crypto.getRandomValues(new Uint8Array(32))
    return "KAM_SECRET_KEY=" + btoa(String.fromCharCode(...bytes))
}

function show() {
    try {
        line.textContent = newKey()
        return true
    } catch {
        line.textContent = "This browser can't make a safe key. Use one of the commands below."
        document.querySelector("[data-copy=key-line]").disabled = renew.disabled = true
        return false
    }
}

async function copy(button) {
    const from = document.getElementById(button.dataset.copy)
    try {
        await navigator.clipboard.writeText(from.textContent)
        button.classList.add("copied")
        setTimeout(() => button.classList.remove("copied"), 2000)
        say("Copied.")
    } catch {
        getSelection().selectAllChildren(from)
        say("The browser didn't allow copying. The text is selected: copy it with Ctrl+C or ⌘C.")
    }
}

for (const button of document.querySelectorAll("[data-copy]")) {
    button.disabled = false
    button.addEventListener("click", () => copy(button))
}
renew.disabled = false
renew.addEventListener("click", () => {
    if (show()) say("Here is a new key.")
})
show()

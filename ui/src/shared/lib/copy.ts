/**
 * Copies text. Browsers only offer their clipboard on secure addresses, so on plain http, such as a home network,
 * the older way is used. It selects the text for a moment and leaves the focus where it is.
 */
export async function copy(text: string) {
    if (navigator.clipboard)
        try {
            return await navigator.clipboard.writeText(text)
        } catch {
            // Not allowed here. The older way may still work.
        }
    const selection = getSelection()
    const before = selection?.rangeCount ? selection.getRangeAt(0).cloneRange() : undefined
    const holder = document.createElement("span")
    holder.textContent = text || " "
    holder.style.cssText =
        "position:fixed;top:0;left:0;opacity:0;white-space:pre;user-select:text;-webkit-user-select:text"
    let copied = false
    const write = (event: ClipboardEvent) => {
        if (!event.clipboardData) return
        event.preventDefault()
        event.stopImmediatePropagation()
        event.clipboardData.setData("text/plain", text)
        copied = true
    }
    // Nothing outside an open window can be selected.
    const home = [...document.querySelectorAll("dialog:modal")].at(-1) ?? document.body
    home.append(holder)
    addEventListener("copy", write, true)
    try {
        selection?.removeAllRanges()
        const range = document.createRange()
        range.selectNodeContents(holder)
        selection?.addRange(range)
        copied = document.execCommand("copy") && copied
    } finally {
        removeEventListener("copy", write, true)
        holder.remove()
        selection?.removeAllRanges()
        if (before) selection?.addRange(before)
    }
    if (!copied) throw new Error("The browser did not allow copying.")
}

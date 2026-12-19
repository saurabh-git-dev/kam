const EDGE = 110
const FASTEST = 26

// How fast to scroll along one axis: towards the near edge, faster the closer the pointer is to it.
function step(at: number, start: number, end: number) {
    const edge = Math.min(EDGE, (end - start) / 4)
    const into = at < start + edge ? at - start - edge : at > end - edge ? at - end + edge : 0
    return FASTEST * Math.max(-1, Math.min(1, (2 * into) / edge))
}

// Browsers barely scroll a nested area during a drag. Scroll it near its edges, faster the closer the pointer gets and the longer it stays.
export function scrollWhileDragging(area: HTMLElement) {
    let x = 0
    let y = 0
    // Browsers report a drag several times a second, also when the pointer rests.
    let reported = -Infinity
    let frame = 0
    let held = 0
    function tick() {
        const box = area.getBoundingClientRect()
        const moving = performance.now() - reported < 600
        const down = moving ? step(y, box.top, box.bottom) : 0
        held = down ? held + 1 : 0
        // Up to three times faster after two seconds, to cross long columns.
        if (moving) area.scrollBy(step(x, box.left, box.right), down * (1 + Math.min(2, held / 60)))
        frame = requestAnimationFrame(tick)
    }
    function follow(event: DragEvent) {
        x = event.clientX
        y = event.clientY
        reported = performance.now()
    }
    // The dragged card can disappear, and then nothing reports the end of the drag. The pointer is silent during a drag,
    // so when it moves again the drag is over.
    const stop = new AbortController()
    const options = { capture: true, signal: stop.signal }
    stop.signal.addEventListener("abort", () => cancelAnimationFrame(frame))
    document.addEventListener("dragover", follow, options)
    document.addEventListener("drop", () => stop.abort(), options)
    document.addEventListener("dragend", () => stop.abort(), options)
    document.addEventListener("pointermove", () => reported > 0 && stop.abort(), options)
    frame = requestAnimationFrame(tick)
}

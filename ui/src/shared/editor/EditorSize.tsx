import { useRef, useState, type RefObject } from "react"

const smallest = 60
const largest = () => Math.round(innerHeight * 0.55)
const fit = (height: number) => Math.round(Math.min(largest(), Math.max(smallest, height)))

/** The height someone chose for an editor, or 0 while it grows with its text. */
export function useEditorSize(root: RefObject<HTMLDivElement | null>) {
    const [height, setHeight] = useState(0)
    const field = () => root.current?.querySelector<HTMLElement>("textarea, .tiptap")
    return {
        height,
        now: () => height || field()?.offsetHeight || smallest,
        set: (next: number) => setHeight(fit(next)),
        toggle: () => setHeight(height ? 0 : largest()),
        /** A new comment stands at the bottom of its panel, so it grows upwards. */
        upwards: () => !!root.current?.closest(".composer"),
    }
}

export function SizeGrip({
    size,
    label,
}: {
    size: ReturnType<typeof useEditorSize>
    label: string
}) {
    // A double tap on a phone, which does not always send a double-click.
    const lastTap = useRef(0)
    return (
        <div
            className="h-2.5 flex-none cursor-ns-resize touch-none before:mx-auto before:mt-1 before:mb-0.75 before:block before:h-0.75 before:w-9 before:rounded-[3px] before:bg-line-strong hover:before:bg-primary focus-visible:before:bg-primary in-[.composer]:order-first"
            role="separator"
            tabIndex={0}
            aria-orientation="horizontal"
            aria-label={"Height of " + label.toLowerCase()}
            aria-valuemin={smallest}
            aria-valuemax={largest()}
            aria-valuenow={size.height || smallest}
            title="Drag to make the box bigger or smaller. Double-click to make it as big as it goes, or back."
            onDoubleClick={size.toggle}
            onKeyDown={(event) => {
                if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return
                event.preventDefault()
                size.set(size.now() + ((event.key === "ArrowUp") === size.upwards() ? 24 : -24))
            }}
            onPointerDown={(event) => {
                if (event.pointerType === "touch") {
                    const now = event.timeStamp
                    if (now - lastTap.current < 300) {
                        lastTap.current = 0
                        event.preventDefault()
                        return size.toggle()
                    }
                    lastTap.current = now
                }
                const grip = event.currentTarget
                const from = event.clientY
                const start = size.now()
                const way = size.upwards() ? -1 : 1
                event.preventDefault()
                grip.setPointerCapture(event.pointerId)
                const move = (next: PointerEvent) =>
                    Math.abs(next.clientY - from) > 2 &&
                    size.set(start + way * (next.clientY - from))
                const stop = () => {
                    grip.removeEventListener("pointermove", move)
                    grip.removeEventListener("pointerup", stop)
                    grip.removeEventListener("pointercancel", stop)
                }
                grip.addEventListener("pointermove", move)
                grip.addEventListener("pointerup", stop)
                grip.addEventListener("pointercancel", stop)
            }}
        />
    )
}

import { useCallback, useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { react } from "./coordinator"
import { LivelyMark, useLively, useReaction } from "./LivelyMark"

const size = 24
const rise = 22
const wait = (ms: number) => new Promise((done) => setTimeout(done, ms))

/**
 * Once when a sheet opens, the mark peeks over its top right corner, looks at it, blinks and ducks back. It stands in
 * a window just above the sheet's edge, so it seems to come from behind it. `sheet` finds the sheet on the page.
 */
export function PeekOver({ sheet }: { sheet: string }) {
    const { on } = useLively()
    const { handleRef } = useReaction()
    const [corner, setCorner] = useState<{ left: number; top: number }>()
    const [up, setUp] = useState(false)
    const started = useRef(false)
    const start = useCallback(() => {
        if (started.current) return
        started.current = true
        void react("shortcuts", async () => {
            setUp(true)
            await wait(350)
            await handleRef.current?.play("peek")
            setUp(false)
            await wait(400)
        })
    }, [handleRef])
    useEffect(() => {
        if (!on) return
        // After the sheet's own opening animation, so it is measured where it stays.
        const timer = setTimeout(() => {
            const box = document.querySelector(sheet)?.getBoundingClientRect()
            // Without room above the sheet, as on a phone, it would be cut off; it stays away then.
            if (box && box.top >= rise + 4)
                setCorner({ left: box.right - 16 - size, top: box.top - rise - 4 })
        }, 220)
        return () => clearTimeout(timer)
    }, [on, sheet])
    if (!corner) return null
    return createPortal(
        <span
            aria-hidden
            className="pointer-events-none fixed z-60 overflow-hidden"
            style={{ left: corner.left, top: corner.top, width: size, height: rise + 4 }}
        >
            <span
                className="absolute left-0"
                style={{
                    top: rise + 4,
                    transform: up ? `translateY(${-rise}px)` : undefined,
                    transition: "transform .35s cubic-bezier(.3,1.4,.5,1)",
                }}
            >
                <LivelyMark size={size} handleRef={handleRef} onReady={start} />
            </span>
        </span>,
        document.body,
    )
}

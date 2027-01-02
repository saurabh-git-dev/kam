import { cn } from "@kam/ui"
import type { CharacterHandle, MoodName, Scene } from "@kam/ui/kam-character"
import { Suspense, useEffect, useRef, useState, type ReactNode } from "react"
import { KamCharacter } from "./lazyCharacter"
import { react } from "./coordinator"
import { useLively } from "./LivelyMark"

// For a moment an icon that is already there (a status, an alert) becomes the lively mark, plays one mood and turns
// back. Nothing moves around it: both stand in the same box.

const wait = (ms: number) => new Promise<void>((done) => setTimeout(done, ms))

/** Each new cue plays once. waits: it plays after a reaction on screen instead of being dropped. */
export type SwapCue = { kind: string; mood: MoodName; scene?: () => Scene; waits?: boolean }

export function SwapMark({
    size,
    cue,
    children,
    float = false,
    className,
}: {
    size: number
    /** The mark stands over the middle of what is there, at its own size, instead of in a box of `size`. */
    float?: boolean
    cue?: SwapCue
    children: ReactNode
    className?: string
}) {
    const { on, calm } = useLively()
    const [swapped, setSwapped] = useState(false)
    const ready = useRef<(handle: CharacterHandle) => void>(undefined)
    useEffect(() => {
        if (!cue || !on) return
        void react(
            cue.kind,
            async () => {
                const handle = new Promise<CharacterHandle>((resolve) => (ready.current = resolve))
                setSwapped(true)
                const character = await Promise.race([handle, wait(1500).then(() => undefined)])
                if (character) {
                    await wait(180)
                    await character.play(cue.mood, cue.scene?.())
                }
                setSwapped(false)
                await wait(200)
            },
            { waits: cue.waits },
        )
    }, [cue, on])
    const layer = "grid place-items-center transition-[opacity,scale] duration-180"
    const over = float ? "absolute top-1/2 left-1/2 -translate-1/2" : "absolute inset-0"
    return (
        <span
            className={cn("relative inline-grid shrink-0", className)}
            style={float ? undefined : { width: size, height: size }}
        >
            <span
                className={cn(layer, !float && "absolute inset-0", swapped && "scale-60 opacity-0")}
            >
                {children}
            </span>
            {swapped && (
                <span
                    className={cn(layer, over, "animate-in duration-180 zoom-in-60 fade-in")}
                    aria-hidden
                >
                    <Suspense fallback={null}>
                        <KamCharacter
                            size={size}
                            calm={calm}
                            ref={(handle) => {
                                if (handle) ready.current?.(handle)
                            }}
                        />
                    </Suspense>
                </span>
            )}
        </span>
    )
}

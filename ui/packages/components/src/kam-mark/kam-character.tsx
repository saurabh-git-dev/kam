import { useEffect, useId, useImperativeHandle, useRef, type Ref } from "react"
import { cn } from "../lib/utils"
import { CharacterSvg } from "./character-svg"
import { Critter, wait } from "./critter"
import { runLoop, type LoopName } from "./loops"
import { playMood, type MoodName, type Scene } from "./moods"

export type { LoopName, MoodName, Scene }
export { Critter }

export type CharacterHandle = {
    /** Plays one mood; a mood asked for while one plays is dropped. */
    play: (mood: MoodName, scene?: Scene) => Promise<void>
    critter: () => Critter | undefined
}

/**
 * kam's mark as a small lively character: a side note beside what happened, never the thing to look at. It takes no
 * clicks, no focus and is hidden from screen readers. `flat` keeps the body of the logo (no arms, no shading); `loop`
 * runs for as long as it is set; `idle` blinks now and then.
 */
export function KamCharacter({
    size = 24,
    flat = false,
    pupils = true,
    calm = false,
    idle = false,
    loop,
    className,
    ref,
}: {
    size?: number
    flat?: boolean
    pupils?: boolean
    calm?: boolean
    idle?: boolean
    loop?: LoopName
    className?: string
    ref?: Ref<CharacterHandle>
}) {
    const id = "kc" + useId().replace(/[^a-zA-Z0-9]/g, "")
    const host = useRef<HTMLSpanElement>(null)
    const critter = useRef<Critter>(undefined)
    useEffect(() => {
        const made = new Critter(host.current!, size, calm)
        critter.current = made
        return () => made.stop()
    }, [size, calm, flat])
    useImperativeHandle(ref, () => ({
        critter: () => critter.current,
        play: async (mood, scene) => {
            const c = critter.current
            if (!c || c.busy) return
            c.busy = true
            try {
                await playMood(c, mood, scene)
            } finally {
                c.busy = false
            }
        },
    }))
    useEffect(() => {
        if (!loop) return
        const c = critter.current!
        c.busy = true
        const stop = runLoop(c, loop)
        return () => {
            stop()
            c.busy = false
        }
    }, [loop, size, calm, flat])
    useEffect(() => {
        if (!idle) return
        let timer: ReturnType<typeof setTimeout>
        const tick = () => {
            const c = critter.current
            if (c && !c.busy && !document.hidden) {
                const roll = Math.random()
                if (roll < 0.55) void c.blink()
                else if (roll < 0.68)
                    void c
                        .blink()
                        .then(() => wait(70))
                        .then(() => c.blink())
                else if (!flat) void c.twitch()
            }
            timer = setTimeout(tick, 2000 + Math.random() * 3000)
        }
        timer = setTimeout(tick, 600 + Math.random() * 2000)
        return () => clearTimeout(timer)
    }, [idle, flat])
    return (
        <span
            ref={host}
            aria-hidden
            className={cn(
                "pointer-events-none relative inline-block shrink-0 align-middle leading-none select-none",
                className,
            )}
            style={{ width: size, height: size }}
        >
            <CharacterSvg id={id} size={size} flat={flat} pupils={pupils} />
        </span>
    )
}

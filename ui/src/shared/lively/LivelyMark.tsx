import { KamMark } from "@kam/ui"
import type { CharacterHandle, LoopName, MoodName, Scene } from "@kam/ui/kam-character"
import { Suspense, useCallback, useRef, useState, useSyncExternalStore } from "react"
import { KamCharacter } from "./lazyCharacter"
import { livelyNow, react, subscribeLively } from "./coordinator"

// The lively mark where a feature places it. Its code loads when a page first shows it; until then, and when the
// person turned it off, the flat mark stands in the same spot at the same size.

/** Whether the lively mark is on, and whether only its face may change. */
export const useLively = () => useSyncExternalStore(subscribeLively, livelyNow)

export type ShowMood = {
    kind: string
    mood: MoodName
    scene?: () => Scene
    /** After the reaction, or at once when the rules dropped it. */
    done?: () => void
}

export function LivelyMark({
    size,
    loop,
    idle,
    flat,
    pupils,
    onShow,
    handleRef,
    onReady,
    off,
    className,
}: {
    size: number
    loop?: LoopName
    idle?: boolean
    flat?: boolean
    pupils?: boolean
    /** A reaction to play once, when the mark is first on the page. */
    onShow?: ShowMood
    handleRef?: React.RefObject<CharacterHandle | null>
    /** Called once the character is on the page; what it returns is called when it leaves. */
    onReady?: (character: CharacterHandle) => (() => void) | void
    /** What stands here when the person turned the mark off; the flat mark if not given. */
    off?: React.ReactNode
    className?: string
}) {
    const { on, calm } = useLively()
    const shown = useRef(false)
    // A loop waits for the reaction on show, which needs the mark to itself.
    const [settled, setSettled] = useState(!onShow)
    const leave = useRef<(() => void) | void>(undefined)
    const attach = useCallback(
        (character: CharacterHandle | null) => {
            if (handleRef) handleRef.current = character
            leave.current?.()
            leave.current = character ? onReady?.(character) : undefined
            if (!character || !onShow || shown.current) return
            shown.current = true
            requestAnimationFrame(() => {
                void react(onShow.kind, () => character.play(onShow.mood, onShow.scene?.())).then(
                    () => {
                        setSettled(true)
                        onShow.done?.()
                    },
                )
            })
        },
        [handleRef, onShow, onReady],
    )
    const still = <KamMark size={size} className={className} />
    if (!on) return off ?? still
    return (
        <Suspense fallback={still}>
            <KamCharacter
                ref={attach}
                size={size}
                loop={settled ? loop : undefined}
                idle={idle}
                flat={flat}
                pupils={pupils}
                calm={calm}
                className={className}
            />
        </Suspense>
    )
}

/** A mark that reacts to what happens: `handleRef` goes on the LivelyMark, `play` asks the coordinator. */
export function useReaction() {
    const handleRef = useRef<CharacterHandle | null>(null)
    const play = useCallback(
        (kind: string, mood: MoodName, scene?: Scene) =>
            handleRef.current
                ? react(kind, () => handleRef.current!.play(mood, scene))
                : Promise.resolve(false),
        [],
    )
    return { handleRef, play }
}

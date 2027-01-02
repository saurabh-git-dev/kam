import { useEffect, useRef, useState, type RefObject } from "react"
import { LivelyMark, useReaction } from "../../../shared/lively/LivelyMark"

/**
 * The mark beside "Finish setting up": it leans toward the steps and points at them, and when a step gets done
 * while the card is open it hops with its arms up and a pinch of confetti inside the card.
 */
export function SetupGuide({ left, card }: { left: number; card: RefObject<HTMLElement | null> }) {
    const { handleRef, play } = useReaction()
    const [cheering, setCheering] = useState(false)
    const before = useRef(left)
    useEffect(() => {
        if (left < before.current) {
            setCheering(true)
            // The pointing stops first: the hop needs the mark to itself.
            requestAnimationFrame(
                () =>
                    void play("setup-step", "step", { box: card.current }).then(() =>
                        setCheering(false),
                    ),
            )
        }
        before.current = left
    }, [left, play, card])
    return <LivelyMark size={28} loop={cheering ? undefined : "point"} handleRef={handleRef} />
}

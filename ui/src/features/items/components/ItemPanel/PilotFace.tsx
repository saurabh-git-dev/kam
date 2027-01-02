import { KamMark } from "@kam/ui"
import { useState } from "react"
import { LivelyMark, useLively } from "../../../../shared/lively/LivelyMark"
import { useMe } from "../../../../shared/lib/me"
import { usePanel, type Entry } from "./context"

// A reply that was written this shortly before it showed up came while the item was open.
const liveWithinMs = 15_000

/**
 * Pilot's face on its answers: kam's still mark. When Pilot answers the person's own comment while they have the item
 * open, the mark peeks up, nods and waves once in this spot, then settles.
 */
export function PilotFace({ entry: h }: { entry: Entry }) {
    const asked = usePanel().history.answers.get(h.id)
    const me = useMe().data?.id
    const { on } = useLively()
    const [live, setLive] = useState(
        () => !!asked && asked.personId === me && Date.now() - Date.parse(h.at) < liveWithinMs,
    )
    return (
        <span className="relative grid size-(--face,20px) shrink-0 place-items-center">
            {live && on ? (
                <span className="absolute animate-in duration-260 fade-in slide-in-from-bottom-2">
                    <LivelyMark
                        size={22}
                        onShow={{ kind: "pilot-reply", mood: "nod", done: () => setLive(false) }}
                    />
                </span>
            ) : (
                <KamMark size={16} className="animate-in duration-200 fade-in" />
            )}
        </span>
    )
}

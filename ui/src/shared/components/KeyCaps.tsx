import { Kbd, KbdGroup } from "@kam/ui"
import { keyCaps, keysText } from "../keyboard/keys"

/** A shortcut's keys as key caps: "Ctrl K", or "G then I" for a sequence. */
export function KeyCaps({ keys }: { keys: string }) {
    return (
        <KbdGroup aria-label={keysText(keys)} className="whitespace-nowrap">
            {keyCaps(keys).map((chord, at) => (
                <span key={at} className="inline-flex items-center gap-1" aria-hidden>
                    {at > 0 && <span className="text-xs text-ink-faint">then</span>}
                    {chord.map((cap, place) => (
                        <Kbd key={place}>{cap}</Kbd>
                    ))}
                </span>
            ))}
        </KbdGroup>
    )
}

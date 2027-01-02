import { Badge } from "@kam/ui"
import { ArrowUpRight } from "@kam/ui/icons"
import { fullText, timeText } from "../../../../shared/lib/dates"
import { dollars, tokens } from "../../../settings/components/PilotSettings/providers"
import type { PilotChat } from "../../hooks/usePilotChat"
import { countsOf } from "../Subs/SubBlock"
import { SubState } from "../Subs/SubState"
import { kinds, ranFor, states } from "../Subs/states"

/**
 * How the session stands, under its title: its state first, then where it was asked, what answered and what its sub
 * sessions do. A chat that is simply done, on its own, needs no such line.
 */
export function SessionStrip({ chat }: { chat: PilotChat }) {
    const data = chat.chat.data
    if (!data) return null
    const subs = chat.subs.data ?? []
    const { about } = data
    // An answer written in this tab is ahead of what was last read.
    const state = chat.answer || chat.working ? "working" : about.state
    if (state === "done" && !subs.length && !data.elsewhere && !data.parent) return null
    const facts = [
        [about.model, data.parent && about.role].filter(Boolean).join(" · "),
        "started " + timeText(about.startedAt),
        state !== "working" && about.endedAt && ranFor(about),
        about.tokens > 0 && tokens(about.tokens) + " · " + dollars(about.cost),
        subs.length > 0 &&
            countsOf(
                subs,
                subs.every((sub) => sub.kind === "collector"),
            ),
    ].filter(Boolean)
    return (
        <div
            className="flex shrink-0 flex-wrap items-center gap-x-2 gap-y-0.5 border-b border-line px-4 py-1.5 text-[13px] text-ink-faint"
            aria-label="How this session stands"
        >
            <span className="flex items-center gap-1.5 font-medium text-ink">
                <SubState state={state} />
                {states[state].label}
            </span>
            {data.parent && <Badge variant="outline">{kinds[about.kind]}</Badge>}
            {data.elsewhere && (
                <span className="flex min-w-0 items-center gap-1">
                    <span className="truncate">
                        {[data.place, data.placeName].filter(Boolean).join(" · ")}
                    </span>
                    {data.placeLink && (
                        <a
                            className="inline-flex shrink-0 items-center text-primary-text"
                            href={data.placeLink}
                            target="_blank"
                            rel="noreferrer"
                            aria-label={"Open it in " + data.place}
                        >
                            <ArrowUpRight size={14} aria-hidden />
                        </a>
                    )}
                </span>
            )}
            <span title={fullText(about.startedAt)}>{facts.join(" · ")}</span>
        </div>
    )
}

/** In place of the box to write in, for a session that is continued where it was asked. */
export function Elsewhere({ chat }: { chat: PilotChat }) {
    const data = chat.chat.data
    if (!data?.elsewhere) return null
    return (
        <p className="shrink-0 border-t border-line px-4 py-3 text-center text-[13px] text-ink-faint">
            Asked in {[data.place, data.placeName].filter(Boolean).join(" · ")}.{" "}
            {data.placeLink ? (
                <a
                    className="text-primary-text underline"
                    href={data.placeLink}
                    target="_blank"
                    rel="noreferrer"
                >
                    Continue there
                </a>
            ) : (
                "It is continued there."
            )}
        </p>
    )
}

import { Chip, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { reactedBy, useReactions } from "../../hooks/useReactions"
import { usePanel, type Entry } from "./context"
import { ReactionPicker } from "./ReactionPicker"

/** A reaction is a pill, as a label is: its emoji and count, tinted when one of them is mine. */
const pill = "h-ctl-sm rounded-full px-2"

function useCommentReactions(h: Entry) {
    const { url, history } = usePanel()
    return useReactions(url, history.reactions.get(h.id) ?? [], h.id)
}

/** The reactions under a comment's text, once it has one, with the button to add another. */
export function Reactions({ entry: h }: { entry: Entry }) {
    const { groups, toggle, pending, error } = useCommentReactions(h)
    if (!groups.length) return <ErrorText error={error} className="text-xs text-bad" />
    return (
        <div
            className="mt-2 flex flex-wrap items-center gap-1.5"
            role="group"
            aria-label="Reactions"
        >
            {groups.map((g) => (
                <Tooltip key={g.emoji} delay={250}>
                    <TooltipTrigger
                        render={
                            <Chip
                                variant={g.mine ? "on" : "default"}
                                className={pill + (g.mine ? " border-primary/50" : "")}
                                render={
                                    <button
                                        type="button"
                                        aria-label={
                                            reactedBy(g) +
                                            (g.mine ? ". Click to take yours off" : "")
                                        }
                                    />
                                }
                            />
                        }
                        aria-pressed={g.mine}
                        disabled={pending}
                        onClick={() => toggle(g.emoji)}
                    >
                        <span>{g.emoji}</span>
                        <span className="tabular-nums">{g.count}</span>
                    </TooltipTrigger>
                    <TooltipContent>{reactedBy(g)}</TooltipContent>
                </Tooltip>
            ))}
            <ReactionPicker label={"React to the comment by " + h.name} onPick={toggle} />
            <ErrorText error={error} className="text-xs text-bad" />
        </div>
    )
}

/** The react button in a comment's header. */
export function ReactButton({ entry: h }: { entry: Entry }) {
    const { toggle, error } = useCommentReactions(h)
    return (
        <>
            <ReactionPicker label={"React to " + h.name} onPick={toggle} />
            <ErrorText error={error} className="text-xs text-bad" />
        </>
    )
}

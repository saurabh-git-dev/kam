import { Tooltip, TooltipContent, TooltipTrigger, cn } from "@kam/ui"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { reactedBy, useReactions } from "../../hooks/useReactions"
import { chipLooks } from "../CardDetails/DetailChip"
import { usePanel, type Entry } from "./context"
import { ReactionPicker } from "./ReactionPicker"

/** The reactions under a comment, as chips with their count, and after them the smiley that adds one, always shown.
 * A click on a chip puts the reader's own on or takes it off. */
export function Reactions({ entry: h }: { entry: Entry }) {
    const { url, history } = usePanel()
    const { groups, toggle, pending, error } = useReactions(
        url,
        history.reactions.get(h.id) ?? [],
        h.id,
    )
    return (
        <div
            className="mt-1.5 flex flex-wrap items-center gap-1"
            role="group"
            aria-label="Reactions"
        >
            {groups.map((g) => (
                <Tooltip key={g.emoji} delay={250}>
                    <TooltipTrigger
                        render={
                            <button
                                type="button"
                                aria-label={
                                    reactedBy(g) + (g.mine ? ". Click to take yours off" : "")
                                }
                            />
                        }
                        aria-pressed={g.mine}
                        disabled={pending}
                        className={cn(
                            chipLooks.bordered,
                            "h-6 text-xs",
                            g.mine && "border-(--link) bg-soft text-foreground",
                        )}
                        onClick={() => toggle(g.emoji)}
                    >
                        <span>{g.emoji}</span>
                        <span className="tabular-nums">{g.count}</span>
                    </TooltipTrigger>
                    <TooltipContent>{reactedBy(g)}</TooltipContent>
                </Tooltip>
            ))}
            <ReactionPicker label={"React to the comment by " + h.name} onPick={toggle} />
            <ErrorText error={error} className="text-xs text-red-600" />
        </div>
    )
}

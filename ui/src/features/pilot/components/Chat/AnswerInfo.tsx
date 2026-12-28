import type { Used } from "@kam/api"
import { buttonVariants, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Info } from "@kam/ui/icons"
import { dollars, tokens } from "../../../settings/components/PilotSettings/providers"

/** How long an answer took, such as 4.1 s or 2 min 5 s. */
const took = (ms: number) => {
    const seconds = ms / 1000
    if (seconds < 60) return seconds.toFixed(1) + " s"
    return Math.floor(seconds / 60) + " min " + Math.round(seconds % 60) + " s"
}

/** The details of an answer behind an icon: where it was asked, the model, what it used and how long it took. */
export function AnswerInfo({
    used,
    place,
    failed,
}: {
    used?: Used
    place: string
    failed: boolean
}) {
    const facts = [["Place", place]]
    if (used)
        facts.push(
            ["Model", used.model],
            ["Used", tokens(used.tokens) + " · " + dollars(used.cost)],
            ["Took", took(used.durationMs)],
        )
    if (place !== "Pilot Chat") facts.push(["Posted there", failed ? "No" : "Yes"])
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <button
                        type="button"
                        className={
                            buttonVariants({ variant: "ghost", size: "icon-sm" }) + " ml-auto"
                        }
                        aria-label="About this answer"
                    />
                }
            >
                <Info />
            </TooltipTrigger>
            <TooltipContent>
                <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-xs">
                    {facts.map(([name, value]) => (
                        <div key={name} className="contents">
                            <dt className="opacity-70">{name}</dt>
                            <dd>{value}</dd>
                        </div>
                    ))}
                </dl>
            </TooltipContent>
        </Tooltip>
    )
}

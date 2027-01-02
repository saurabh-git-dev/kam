import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { fullText } from "../../../../shared/lib/dates"

// What failed, in one line people can read, with the server's own text folded under Details for whoever fixes it.
export function Failure({
    doing,
    at,
    error,
}: {
    doing?: string
    at?: string | number | null
    error: string
}) {
    const what = doing ? "Failed while " + doing.charAt(0).toLowerCase() + doing.slice(1) : "Failed"
    return (
        <Collapsible className="mt-0.5 text-xs">
            <div className="flex flex-wrap items-center gap-x-2">
                <span className="text-bad">
                    {what}
                    {at ? " · " + fullText(at) : ""}
                </span>
                <CollapsibleTrigger className="group flex items-center gap-0.5 text-ink-faint hover:text-ink">
                    <ChevronRight
                        size={14}
                        aria-hidden
                        className="transition-transform group-aria-expanded:rotate-90"
                    />
                    Details
                </CollapsibleTrigger>
            </div>
            <CollapsibleContent className="mt-1 rounded-md bg-hover px-3 py-2 font-mono wrap-anywhere">
                {error}
            </CollapsibleContent>
        </Collapsible>
    )
}

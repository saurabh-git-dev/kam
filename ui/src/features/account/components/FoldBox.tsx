import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import type { ReactNode } from "react"

/** A block of the security settings that folds open: its title, a line about it and badges in the header, the rest inside. */
export function FoldBox({
    title,
    about,
    badges,
    children,
}: {
    title: string
    about: ReactNode
    badges?: ReactNode
    children: ReactNode
}) {
    return (
        <Collapsible className="rounded-xl border bg-panel">
            <CollapsibleTrigger className="group flex w-full flex-wrap items-center gap-x-3 gap-y-2 rounded-xl px-4 py-3 text-left hover:bg-soft">
                <ChevronRight
                    size={15}
                    aria-hidden
                    className="text-muted transition-transform group-aria-expanded:rotate-90"
                />
                <span className="grid min-w-0 flex-1">
                    <strong className="font-semibold">{title}</strong>
                    <small className="text-sm text-muted">{about}</small>
                </span>
                {badges && (
                    <span
                        aria-label={title + " now"}
                        className="flex flex-wrap items-center gap-1.5"
                    >
                        {badges}
                    </span>
                )}
            </CollapsibleTrigger>
            <CollapsibleContent className="grid gap-4 border-t p-4">{children}</CollapsibleContent>
        </Collapsible>
    )
}

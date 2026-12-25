import { useState } from "react"
import { Collapsible, CollapsibleContent, CollapsibleTrigger, sidePanelLink } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { AppLink } from "../../../shared/components/AppLink"
import type { MenuGroup } from "../../../shared/components/SideMenu"

// Groups that are rarely needed start folded, unless the open section is in one.
const folded = new Set(["Connections", "Delivery", "Records"])

const titleClass = "px-2 py-1 text-[11px] font-semibold tracking-wider text-muted uppercase"

/** One group of the Settings sections. */
export function SettingsGroup({
    group: { title, entries },
    current,
    choose,
}: {
    group: MenuGroup
    current: string
    choose: () => void
}) {
    const holds = entries.some((one) => one.id === current)
    const [open, setOpen] = useState(!folded.has(title ?? "") || holds)
    // Moving to a section of a folded group opens it.
    const [shown, setShown] = useState(holds)
    if (shown !== holds) {
        setShown(holds)
        if (holds) setOpen(true)
    }
    const links = entries.map(({ id, label, Icon, href }) => (
        <AppLink
            key={id}
            href={href}
            className={sidePanelLink}
            aria-current={id === current ? "page" : undefined}
            onClick={choose}
        >
            <Icon size={16} />
            <span className="truncate">{label}</span>
        </AppLink>
    ))
    if (!title || !folded.has(title))
        return (
            <div role="group" aria-label={title} className="mb-3">
                {title && (
                    <span aria-hidden className={"block " + titleClass}>
                        {title}
                    </span>
                )}
                {links}
            </div>
        )
    return (
        <Collapsible open={open} onOpenChange={setOpen} className="mb-3">
            <CollapsibleTrigger
                className={
                    "group flex w-full items-center justify-between rounded-md hover:text-foreground " +
                    titleClass
                }
            >
                {title}
                <ChevronRight
                    size={14}
                    aria-hidden
                    className="transition-transform group-aria-expanded:rotate-90"
                />
            </CollapsibleTrigger>
            <CollapsibleContent role="group" aria-label={title}>
                {links}
            </CollapsibleContent>
        </Collapsible>
    )
}

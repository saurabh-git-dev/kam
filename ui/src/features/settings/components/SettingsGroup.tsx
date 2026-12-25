import { useState } from "react"
import { Collapsible, CollapsibleContent, CollapsibleTrigger, sidePanelLink } from "@kam/ui"
import { ChevronRight } from "@kam/ui/icons"
import { AppLink } from "../../../shared/components/AppLink"
import type { MenuGroup } from "../../../shared/components/SideMenu"

// Every group folds. Those rarely needed start folded, unless the open section is in one.
const folded = new Set(["Connections", "Delivery", "Records"])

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
    // Moving to a section of a closed group opens it.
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
    if (!title) return <div className="mb-3">{links}</div>
    return (
        <Collapsible open={open} onOpenChange={setOpen} className="mb-3">
            <CollapsibleTrigger className="group flex w-full items-center justify-between rounded-md px-2 py-1 text-[11px] font-semibold tracking-wider text-muted uppercase hover:text-foreground">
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

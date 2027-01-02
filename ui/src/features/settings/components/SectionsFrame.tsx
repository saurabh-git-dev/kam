import { useState, type ComponentType, type ReactNode } from "react"
import { SidePanel, sidePanelList } from "@kam/ui"
import { List, X } from "@kam/ui/icons"
import { TipButton } from "../../pilot/TipButton"
import { SettingsGroup } from "./SettingsGroup"

export type MenuGroup = {
    title?: string
    entries: { id: string; label: string; Icon: ComponentType<{ size?: number }>; href: string }[]
}

/**
 * Sections in a list beside the page, as Pilot lists its chats: the workspace's Settings and a project's. On a small
 * screen the list starts open over the page, and closing it shows the page.
 */
export function SectionsFrame({
    label,
    heading,
    groups,
    current,
    top,
    children,
}: {
    label: string
    // What the list is of, at its top on a small screen.
    heading: ReactNode
    groups: MenuGroup[]
    current: string
    /** Above the list, such as the switch between the two halves of Settings. */
    top?: ReactNode
    children: ReactNode
}) {
    const [open, setOpen] = useState(() => !window.matchMedia("(min-width: 768px)").matches)
    // Choosing a section closes the list on a phone.
    const [shown, setShown] = useState(current)
    if (shown !== current) {
        setShown(current)
        setOpen(false)
    }
    const entry = groups.flatMap((group) => group.entries).find((one) => one.id === current)
    const closeLabel = "Close " + label.toLowerCase() + " sections"
    return (
        <div className="relative flex min-h-0 flex-1">
            <SidePanel
                label={label}
                open={open}
                close={() => setOpen(false)}
                closeLabel={closeLabel}
            >
                <div className="flex items-center gap-2 p-1 text-sm font-semibold md:hidden">
                    {heading}
                    <TipButton
                        label={closeLabel}
                        className="ml-auto"
                        onClick={() => setOpen(false)}
                    >
                        <X />
                    </TipButton>
                </div>
                {top}
                <nav aria-label={label} className={sidePanelList}>
                    {groups.map((group) => (
                        <SettingsGroup
                            key={group.title ?? ""}
                            group={group}
                            current={current}
                            choose={() => setOpen(false)}
                        />
                    ))}
                </nav>
            </SidePanel>
            <section className="flex min-w-0 flex-1 flex-col" aria-label={entry?.label}>
                <header className="flex min-h-11 shrink-0 items-center gap-1.5 border-b border-line px-4 md:hidden">
                    <TipButton
                        label={"Show " + label.toLowerCase() + " sections"}
                        onClick={() => setOpen(true)}
                    >
                        <List />
                    </TipButton>
                    <h2 className="truncate text-sm font-semibold">{entry?.label}</h2>
                </header>
                <div className="min-h-0 flex-1 overflow-auto">
                    <div className="mx-auto max-w-4xl px-4 py-6 sm:p-8">{children}</div>
                </div>
            </section>
        </div>
    )
}

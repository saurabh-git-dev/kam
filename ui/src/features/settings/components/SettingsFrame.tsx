import { useState, type ReactNode } from "react"
import { SidePanel } from "@kam/ui"
import { List, X } from "@kam/ui/icons"
import { AppMark } from "../../../shared/components/AppMark"
import type { Me } from "../../../shared/lib/me"
import { TipButton } from "../../pilot/TipButton"
import { settingsMenu } from "../settingsMenu"
import { SettingsGroup } from "./SettingsGroup"

/**
 * Settings with its sections in a list beside the page, as Pilot lists its chats. On a small screen the list starts
 * open over the page, and closing it shows the page.
 */
export function SettingsFrame({
    me,
    current,
    children,
}: {
    me: Me
    current: string
    children: ReactNode
}) {
    const [open, setOpen] = useState(() => !window.matchMedia("(min-width: 768px)").matches)
    // Choosing a section closes the list on a phone.
    const [shown, setShown] = useState(current)
    if (shown !== current) {
        setShown(current)
        setOpen(false)
    }
    const groups = settingsMenu(me)
    const entry = groups.flatMap((group) => group.entries).find((one) => one.id === current)
    return (
        <div className="relative flex min-h-0 flex-1">
            <SidePanel
                label="Settings"
                open={open}
                close={() => setOpen(false)}
                closeLabel="Close settings sections"
            >
                <div className="flex items-center gap-2 p-1 text-sm font-semibold md:hidden">
                    <AppMark size={28} className="shrink-0" />
                    <span className="truncate" title={me.instance}>
                        {me.instance}
                    </span>
                    <TipButton
                        label="Close settings sections"
                        className="ml-auto"
                        onClick={() => setOpen(false)}
                    >
                        <X />
                    </TipButton>
                </div>
                <nav aria-label="Settings" className="min-h-0 grow overflow-y-auto">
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
                    <TipButton label="Show settings sections" onClick={() => setOpen(true)}>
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

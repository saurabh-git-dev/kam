import { useState, type ReactNode } from "react"
import { Button, SidePanel, sidePanelLink } from "@kam/ui"
import { ChevronLeft, List } from "@kam/ui/icons"
import { AppLink } from "../../../shared/components/AppLink"
import type { Me } from "../../../shared/lib/me"
import { useShowNavigation } from "../../../shared/lib/navigation"
import { TipButton } from "../../pilot/TipButton"
import { settingsMenu } from "../settingsMenu"

/**
 * Settings with its sections in a list beside the page, as Pilot lists its chats. On a small screen the list starts
 * open over the page, and Back leads to the workspace menu.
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
    const showNavigation = useShowNavigation()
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
                <Button
                    variant="ghost"
                    size="sm"
                    className="self-start md:hidden"
                    onClick={() => {
                        setOpen(false)
                        showNavigation()
                    }}
                >
                    <ChevronLeft />
                    Back
                </Button>
                <nav aria-label="Settings" className="min-h-0 grow overflow-y-auto">
                    {groups.map(({ title, entries }) => (
                        <div key={title ?? ""} role="group" aria-label={title} className="mb-3">
                            {title && (
                                <span
                                    aria-hidden
                                    className="block px-2 py-1 text-[11px] font-semibold tracking-wider text-muted uppercase"
                                >
                                    {title}
                                </span>
                            )}
                            {entries.map(({ id, label, Icon, href }) => (
                                <AppLink
                                    key={id}
                                    href={href}
                                    className={sidePanelLink}
                                    aria-current={id === current ? "page" : undefined}
                                    onClick={() => setOpen(false)}
                                >
                                    <Icon size={16} />
                                    <span className="truncate">{label}</span>
                                </AppLink>
                            ))}
                        </div>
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

import { useId, useState, type ComponentType, type ReactNode } from "react"
import { NarrowMenuButton } from "./NarrowMenuButton"
import { AppLink } from "./AppLink"

export type MenuGroup = {
    title?: string
    entries: { id: string; label: string; Icon: ComponentType<{ size?: number }>; href: string }[]
}

/** A page with its menu on the left. On a narrow screen the menu opens from a button above the page. */
export function WithSideMenu({
    label,
    groups,
    current,
    children,
}: {
    label: string
    groups: MenuGroup[]
    current: string
    children: ReactNode
}) {
    const [open, setOpen] = useState(false)
    const menu = useId()
    const entry = groups.flatMap((group) => group.entries).find((one) => one.id === current)
    return (
        <div className="mx-auto grid max-w-6xl grid-cols-[minmax(0,1fr)] gap-x-10 gap-y-5 px-4 py-6 sm:grid-cols-[190px_minmax(0,1fr)] sm:p-8">
            <NarrowMenuButton
                className="sm:hidden"
                label={label + ": " + (entry?.label ?? "Menu")}
                open={open}
                controls={menu}
                toggle={() => setOpen(!open)}
            >
                {entry && <entry.Icon size={16} />}
                {entry?.label ?? label}
            </NarrowMenuButton>
            {/* oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- a link chosen inside closes the menu; Enter on a link clicks it too */}
            <nav
                id={menu}
                aria-label={label}
                onClick={(event) => (event.target as HTMLElement).closest("a") && setOpen(false)}
                className={
                    (open ? "grid" : "hidden") +
                    " gap-3 text-sm sm:sticky sm:top-8 sm:flex sm:flex-col sm:gap-1 sm:self-start"
                }
            >
                {groups.map(({ title, entries }) => (
                    <div
                        key={title ?? ""}
                        role="group"
                        aria-label={title}
                        className="grid grid-cols-2 gap-1 sm:mb-4 sm:flex sm:flex-col"
                    >
                        {title && (
                            <span
                                aria-hidden
                                className="col-span-full px-3 text-[11px] font-semibold tracking-wider text-muted uppercase sm:self-start sm:pb-1"
                            >
                                {title}
                            </span>
                        )}
                        {entries.map(({ id, label: name, Icon, href }) => (
                            <AppLink
                                key={id}
                                href={href}
                                aria-current={current === id ? "page" : undefined}
                                className={
                                    "flex min-h-10 min-w-0 shrink-0 items-center gap-2 rounded-md px-3 py-2 sm:min-h-0 sm:whitespace-nowrap " +
                                    (current === id
                                        ? "bg-soft font-medium text-accent"
                                        : "text-muted hover:bg-soft")
                                }
                            >
                                <Icon size={16} />
                                {name}
                            </AppLink>
                        ))}
                    </div>
                ))}
            </nav>
            <div className="min-w-0">{children}</div>
        </div>
    )
}

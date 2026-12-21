import { useState } from "react"
import { AppLink } from "../shared/components/AppLink"
import { Box, ChevronRight, FolderKanban, RefreshCw, Layers, Settings2 } from "@kam/ui/icons"
import type { Area } from "../features/projects/projectArea"
import { cn } from "@kam/ui"

// A link in the side bar. A <summary> drops its marker.
export const navLink = cn(
    "flex w-full list-none items-center gap-2.25 rounded-[7px] p-2 text-[13px] font-medium transition-colors hover:bg-muted aria-[current]:bg-primary/12 aria-[current]:text-(--link) [&::-webkit-details-marker]:hidden",
)

export const sections = [
    ["items", "Items", Layers],
    ["cycles", "Cycles", RefreshCw],
    ["modules", "Modules", Box],
    ["settings", "Settings", Settings2],
] as const

export const sectionURL = (project: string, section: Area) =>
    project + (section === "items" ? "" : "?section=" + section)

/** The name opens the items. The button after it shows the other pages of the project. */
export function ProjectEntry({
    project,
    url,
    area,
    color,
    unread,
}: {
    project: { key: string; name: string }
    url: string
    /** The page that is open, when it is one of this project. */
    area?: Area
    color: string
    /** How many unread notifications the person has about its items. */
    unread: number
}) {
    const [open, setOpen] = useState(false)
    return (
        <div>
            <div className="relative">
                <AppLink
                    className={navLink + (unread > 0 ? " pr-17" : " pr-8")}
                    href={url}
                    aria-current={area && !(open && area !== "items") ? "page" : undefined}
                >
                    <FolderKanban color={color} size={15} className="shrink-0" />
                    <span className="truncate" title={project.name}>
                        {project.name}
                    </span>
                </AppLink>
                {unread > 0 && (
                    <AppLink
                        className="absolute top-1/2 right-8 -translate-y-1/2 rounded-sm bg-blue-500/10 px-1.5 text-xs font-medium text-accent hover:bg-blue-500/20 max-md:right-10 max-md:px-2 max-md:py-1.5"
                        href={url + "?unread=1"}
                        title="Show what is unread"
                        aria-label={unread + " unread in " + project.name}
                    >
                        {unread > 99 ? "99+" : unread}
                    </AppLink>
                )}
                <button
                    className="absolute top-1.5 right-1 rounded-sm p-1 text-muted hover:bg-soft hover:text-foreground max-md:top-0 max-md:right-0 max-md:p-2.75"
                    aria-expanded={open}
                    aria-label={"Pages of " + project.name}
                    onClick={() => setOpen(!open)}
                >
                    <ChevronRight
                        size={14}
                        className={"transition-transform " + (open ? "rotate-90" : "")}
                    />
                </button>
            </div>
            {open && (
                <div className="ml-3.5 border-l pl-2">
                    {sections.slice(1).map(([value, title, Icon]) => (
                        <AppLink
                            key={value}
                            className={navLink}
                            aria-current={area === value ? "page" : undefined}
                            href={sectionURL(url, value)}
                        >
                            <Icon size={15} />
                            {title}
                        </AppLink>
                    ))}
                </div>
            )}
        </div>
    )
}

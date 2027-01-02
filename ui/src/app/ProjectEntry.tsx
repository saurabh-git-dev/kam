import { useState, type ReactNode } from "react"
import { AppLink } from "../shared/components/AppLink"
import { ProjectTile } from "../shared/components/ProjectTile"
import { useFeatureCheck } from "../shared/lib/features"
import { Box, ChevronRight, FolderCog, RefreshCw, Layers, Pin } from "@kam/ui/icons"
import type { Area } from "../features/projects/projectArea"
import { cn } from "@kam/ui"

// A link in the side bar. A <summary> drops its marker.
export const navLink = cn(
    "flex h-ctl w-full min-w-0 list-none items-center gap-2.5 rounded-md px-2 text-sm font-medium text-ink-soft focus-ring transition-colors duration-120 ease-out not-last:mb-0.5 hover:bg-hover aria-[current]:bg-active aria-[current]:text-ink motion-reduce:transition-none [&::-webkit-details-marker]:hidden",
)

/** A count of unread entries, after a link in the side bar. */
export const unreadBadge =
    "inline-grid h-4.5 min-w-4.5 place-items-center rounded-sm bg-primary-soft px-1 text-xs font-semibold text-primary-text tabular-nums"

export const sections = [
    ["items", "Items", Layers],
    ["cycles", "Cycles", RefreshCw],
    ["modules", "Modules", Box],
    ["settings", "Settings", FolderCog],
] as const

/** The project's sections, without the ones it has switched off. */
export function useProjectSections(projectKey: string | undefined) {
    const on = useFeatureCheck(projectKey)
    return sections.filter(([value]) => (value !== "cycles" && value !== "modules") || on(value))
}

export const sectionURL = (project: string, section: Area) =>
    project + (section === "items" ? "" : "?section=" + section)

export function ProjectEntry({
    project,
    url,
    area,
    unread,
    pinned,
    menu,
}: {
    project: { key: string; name: string }
    url: string
    area?: Area
    unread: number
    pinned?: boolean
    /** The project's ⋯ menu, left of its pages. */
    menu?: ReactNode
}) {
    const [open, setOpen] = useState(!!area && area !== "items")
    const shown = useProjectSections(project.key)
    return (
        <div>
            <div className="relative">
                <AppLink
                    className={cn(navLink, unread > 0 ? "pr-20" : "pr-14")}
                    href={url}
                    aria-current={area && !(open && area !== "items") ? "page" : undefined}
                >
                    <ProjectTile project={project} />
                    <span className="truncate" title={project.name}>
                        {project.name}
                    </span>
                    {pinned && (
                        <Pin size={14} className="shrink-0 text-ink-faint" aria-label="Pinned" />
                    )}
                </AppLink>
                {unread > 0 && (
                    <AppLink
                        className={cn(
                            unreadBadge,
                            "absolute top-1/2 right-14 -translate-y-1/2 focus-ring hover:brightness-95",
                        )}
                        href={url + "?unread=1"}
                        title="Show what is unread"
                        aria-label={unread + " unread in " + project.name}
                    >
                        {unread > 99 ? "99+" : unread}
                    </AppLink>
                )}
                {menu && <span className="absolute top-1/2 right-7 -translate-y-1/2">{menu}</span>}
                <button
                    className="absolute top-1/2 right-1 grid size-6 -translate-y-1/2 place-items-center rounded-sm text-ink-faint focus-ring hover:bg-hover hover:text-ink"
                    aria-expanded={open}
                    aria-label={"Pages of " + project.name}
                    onClick={() => setOpen(!open)}
                >
                    <ChevronRight
                        size={14}
                        className={cn(
                            "transition-transform duration-120 motion-reduce:transition-none",
                            open && "rotate-90",
                        )}
                    />
                </button>
            </div>
            {open && (
                // The tree line ends at the middle of the last page, as a tree does.
                <div className="relative ml-4 pl-2 before:absolute before:top-0 before:bottom-3.5 before:left-0 before:w-px before:bg-line">
                    {shown.slice(1).map(([value, title, Icon]) => (
                        <AppLink
                            key={value}
                            className={cn(navLink, "h-ctl-sm")}
                            aria-current={area === value ? "page" : undefined}
                            href={sectionURL(url, value)}
                        >
                            <Icon size={16} />
                            {title}
                        </AppLink>
                    ))}
                </div>
            )}
        </div>
    )
}

import { useState } from "react"
import { AppLink } from "../shared/components/AppLink"
import { useFeatureCheck } from "../shared/lib/features"
import { Box, ChevronRight, RefreshCw, Layers, Settings2 } from "@kam/ui/icons"
import type { Area } from "../features/projects/projectArea"
import { cn } from "@kam/ui"

// A link in the side bar. A <summary> drops its marker.
export const navLink = cn(
    "flex h-ctl-sm w-full min-w-0 list-none items-center gap-2 rounded-md px-2 text-sm font-medium text-ink-soft focus-ring transition-colors duration-120 ease-out not-last:mb-px hover:bg-hover aria-[current]:bg-active aria-[current]:text-ink motion-reduce:transition-none [&::-webkit-details-marker]:hidden",
)

/** A count of unread entries, after a link in the side bar. */
export const unreadBadge =
    "inline-grid h-4.5 min-w-4.5 place-items-center rounded-sm bg-primary-soft px-1 text-xs font-semibold text-primary-text tabular-nums"

export const sections = [
    ["items", "Items", Layers],
    ["cycles", "Cycles", RefreshCw],
    ["modules", "Modules", Box],
    ["settings", "Settings", Settings2],
] as const

/** The project's sections, without the ones it has switched off. */
export function useProjectSections(projectKey: string | undefined) {
    const on = useFeatureCheck(projectKey)
    return sections.filter(([value]) => (value !== "cycles" && value !== "modules") || on(value))
}

export const sectionURL = (project: string, section: Area) =>
    project + (section === "items" ? "" : "?section=" + section)

const dots = ["bg-dot-1", "bg-dot-2", "bg-dot-3", "bg-dot-4", "bg-dot-5", "bg-dot-6"]

/** The same project keeps its colour wherever it is in the list. */
const dotOf = (key: string) => dots[[...key].reduce((sum, c) => sum + c.charCodeAt(0), 0) % 6]

export function ProjectEntry({
    project,
    url,
    area,
    unread,
}: {
    project: { key: string; name: string }
    url: string
    area?: Area
    unread: number
}) {
    const [open, setOpen] = useState(!!area && area !== "items")
    const shown = useProjectSections(project.key)
    return (
        <div>
            <div className="relative">
                <AppLink
                    className={cn(navLink, unread > 0 ? "pr-14" : "pr-8")}
                    href={url}
                    aria-current={area && !(open && area !== "items") ? "page" : undefined}
                >
                    <span
                        aria-hidden
                        className={cn(
                            "grid size-4 shrink-0 place-items-center rounded-sm text-xs leading-none font-semibold text-brand-face",
                            dotOf(project.key),
                        )}
                    >
                        {project.name.slice(0, 1).toUpperCase()}
                    </span>
                    <span className="truncate" title={project.name}>
                        {project.name}
                    </span>
                </AppLink>
                {unread > 0 && (
                    <AppLink
                        className={cn(
                            unreadBadge,
                            "absolute top-1/2 right-8 -translate-y-1/2 focus-ring hover:brightness-95",
                        )}
                        href={url + "?unread=1"}
                        title="Show what is unread"
                        aria-label={unread + " unread in " + project.name}
                    >
                        {unread > 99 ? "99+" : unread}
                    </AppLink>
                )}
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
                <div className="ml-4 border-l border-line pl-2">
                    {shown.slice(1).map(([value, title, Icon]) => (
                        <AppLink
                            key={value}
                            className={navLink}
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

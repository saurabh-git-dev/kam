import { useState } from "react"
import { AppLink } from "../shared/components/AppLink"
import { Box, ChevronRight, FolderKanban, RefreshCw, Layers, Settings2 } from "@kam/ui/icons"
import { useFeatureCheck } from "../shared/lib/features"
import type { Area } from "../features/projects/projectArea"
import { cn } from "@kam/ui"

// A link in the side bar. A <summary> drops its marker.
export const navLink = cn(
    "flex w-full list-none items-center gap-2.25 rounded-[7px] p-2 text-[13px] font-medium transition-colors not-last:mb-0.5 hover:bg-muted aria-[current]:bg-primary/12 aria-[current]:text-(--link) [&::-webkit-details-marker]:hidden",
)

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

export function ProjectEntry({
    project,
    url,
    area,
    color,
    unread,
}: {
    project: { key: string; name: string }
    url: string
    area?: Area
    color: string
    unread: number
}) {
    const [open, setOpen] = useState(false)
    const shown = useProjectSections(project.key)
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
                    {shown.slice(1).map(([value, title, Icon]) => (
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

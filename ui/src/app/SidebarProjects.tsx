import { cn } from "@kam/ui"
import { useState } from "react"
import { ErrorText } from "../shared/components/ErrorText"
import { AppLink } from "../shared/components/AppLink"
import type { Area } from "../features/projects/projectArea"
import { ProjectMenu } from "../features/projects/ProjectMenu"
import { inSidebarOrder, useSidebarProjects } from "../features/projects/useSidebarProjects"
import { ProjectEntry } from "./ProjectEntry"

export type SidebarProject = { id: string; key: string; name: string }

/** The projects in the sidebar, in the person's order: each can be dragged to another place, pinned or hidden. */
export function SidebarProjects({
    projects,
    projectKey,
    area,
    inProject,
}: {
    projects: SidebarProject[]
    projectKey?: string
    area: Area
    inProject: (key: string) => number
}) {
    const sidebar = useSidebarProjects()
    const shown = inSidebarOrder(projects, sidebar.sidebar)
    const hidden = projects.length - shown.length
    const [dragged, setDragged] = useState("")
    const [over, setOver] = useState("")
    // A project moves among the pinned or among the rest, as the sidebar keeps them apart.
    const canDrop = (target: string) =>
        !!dragged && dragged !== target && sidebar.isPinned(dragged) === sidebar.isPinned(target)
    const drag = (id: string) => ({
        draggable: true,
        onDragStart: (event: React.DragEvent) => {
            event.dataTransfer.effectAllowed = "move"
            setDragged(id)
        },
        onDragEnd: () => {
            setDragged("")
            setOver("")
        },
        onDragOver: (event: React.DragEvent) => {
            if (!canDrop(id)) return
            event.preventDefault()
            setOver(id)
        },
        onDragLeave: () => setOver((now) => (now === id ? "" : now)),
        onDrop: () => {
            if (canDrop(id)) sidebar.move(shown, dragged, id)
            setOver("")
        },
    })
    return (
        <nav aria-label="Projects" className="min-h-0 flex-1">
            {shown.map((p) => (
                <div
                    key={p.key}
                    {...drag(p.id)}
                    className={cn(
                        "group/project relative",
                        dragged === p.id && "opacity-50",
                        over === p.id &&
                            "before:absolute before:inset-x-2 before:top-0 before:z-1 before:h-px before:bg-primary",
                    )}
                >
                    <ProjectEntry
                        project={p}
                        url={"/projects/" + encodeURIComponent(p.key)}
                        area={projectKey === p.key ? area : undefined}
                        unread={inProject(p.key)}
                        pinned={sidebar.isPinned(p.id)}
                        menu={
                            <ProjectMenu
                                project={p}
                                sidebar={sidebar}
                                shown={shown}
                                className="opacity-0 group-focus-within/project:opacity-100 group-hover/project:opacity-100 aria-expanded:opacity-100 pointer-coarse:opacity-100"
                            />
                        }
                    />
                </div>
            ))}
            {hidden > 0 && (
                <AppLink
                    href="/projects"
                    className="flex h-ctl-sm items-center rounded-md px-2 text-xs text-ink-faint focus-ring hover:bg-hover hover:text-ink"
                >
                    {hidden === 1 ? "1 hidden project" : hidden + " hidden projects"}
                </AppLink>
            )}
            <ErrorText error={sidebar.problem} />
        </nav>
    )
}

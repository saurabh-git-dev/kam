import type { PreferencesAnswer } from "@kam/api"
import { skipToken, useQuery } from "@tanstack/react-query"
import { lazy, Suspense } from "react"
import type { Area } from "../features/projects/projectArea"
import { inSidebarOrder } from "../features/projects/sidebarOrder"
import { preferencesKeys } from "../shared/api/hooks/preferencesKeys"
import { ProjectEntry } from "./ProjectEntry"

export type SidebarProject = { id: string; key: string; name: string }

export type SidebarProjectsProps = {
    projects: SidebarProject[]
    projectKey?: string
    area: Area
    inProject: (key: string) => number
}

/** The projects the sidebar shows, in the person's order, from the preferences the page has already read. */
export function useShownProjects<P extends SidebarProject>(projects: P[]) {
    const sidebar =
        useQuery<PreferencesAnswer>({ queryKey: preferencesKeys.mine, queryFn: skipToken }).data
            ?.preferences.layout?.sidebar ?? {}
    return { shown: inSidebarOrder(projects, sidebar), sidebar }
}

const SidebarArrange = lazy(() =>
    import("./SidebarArrange").then((m) => ({ default: m.SidebarArrange })),
)

/**
 * The projects in the sidebar, in the person's order, from the preferences the page has already read. What pins,
 * hides and drags them loads after the first screen, which stays small, and then takes the list's place.
 */
export function SidebarProjects(props: SidebarProjectsProps) {
    const { shown, sidebar } = useShownProjects(props.projects)
    const listed = (
        <nav aria-label="Projects" className="min-h-0 flex-1">
            {shown.map((p) => (
                <div key={p.key} className="relative">
                    <ProjectEntry
                        project={p}
                        url={"/projects/" + encodeURIComponent(p.key)}
                        area={props.projectKey === p.key ? props.area : undefined}
                        unread={props.inProject(p.key)}
                        pinned={sidebar.pinned?.includes(p.id)}
                    />
                </div>
            ))}
        </nav>
    )
    return (
        <Suspense fallback={listed}>
            <SidebarArrange {...props} />
        </Suspense>
    )
}

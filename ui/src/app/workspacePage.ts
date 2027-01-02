import type { ProjectCommand } from "../shared/components/CommandMenu"
import type { Area } from "../features/projects/projectArea"
import { can, type Me } from "../shared/lib/me"

/** Which page of the workspace is open, as the routes say. */
export type WorkspacePage = {
    wiki?: boolean
    discussions?: boolean
    docs?: boolean
    pilot?: boolean
    search?: boolean
    mine?: boolean
    inbox?: boolean
    reminders?: boolean
    notFound?: boolean
}

const headings: [keyof WorkspacePage, string][] = [
    ["notFound", "Page not found"],
    ["wiki", "Wiki"],
    ["discussions", "Discussions"],
    ["docs", "Developer docs"],
    ["pilot", "Pilot Chat"],
    ["search", "Search"],
]
const areaHeadings: Record<Area, string> = {
    items: "Work items",
    settings: "Project settings",
    cycles: "Cycles",
    modules: "Modules",
}

/** The page's title in the top bar. */
export function headingOf(page: WorkspacePage, settings: boolean, project: boolean, area: Area) {
    const named = headings.find(([one]) => page[one])
    if (named) return named[1]
    if (settings) return "Settings"
    if (page.inbox) return "Inbox"
    if (page.reminders) return "Reminders"
    if (page.mine) return "My work"
    return project ? areaHeadings[area] : "Projects"
}

/** The command menu's places to go: every page, and each project in the side bar. */
export function navigationOf(
    me: Me,
    projects: { id: string; key: string; name: string }[],
    push: (path: string) => void,
): ProjectCommand[] {
    const pages: [string, string, ProjectCommand["shortcut"]?][] = [
        ["Projects", "/projects"],
        ["My work", "/my-work", "go-my-work"],
        ["Inbox", "/inbox", "go-inbox"],
        ["Wiki", "/wiki"],
        ["Discussions", "/discussions"],
        ["Pilot Chat", "/pilot"],
        ...(can(me, "reminders.read") ? [["Reminders", "/reminders"] as [string, string]] : []),
        ["Search", "/search", "go-search"],
        ["Settings", "/settings/profile"],
        ["Developer docs", "/docs"],
    ]
    return [
        ...pages.map(([label, path, shortcut]) => ({
            id: path,
            label,
            group: "Go to",
            shortcut,
            run: () => push(path),
        })),
        ...projects.map((project) => ({
            id: "project-" + project.id,
            label: project.key + " " + project.name,
            group: "Projects",
            run: () => push("/projects/" + encodeURIComponent(project.key)),
        })),
    ]
}

import {
    BellRing,
    BookOpen,
    FolderKanban,
    Inbox,
    ListChecks,
    MessageSquare,
    Search,
    Settings2,
    Sparkles,
} from "@kam/ui/icons"
import type { ProjectCommand } from "../shared/components/CommandMenu"
import { ProjectTile } from "../shared/components/ProjectTile"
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
    ["pilot", "Pilot chat"],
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
    type Page = [string, string, typeof Inbox | null, ProjectCommand["shortcut"]?]
    const pages: Page[] = [
        ["Projects", "/projects", FolderKanban],
        ["My work", "/my-work", ListChecks, "go-my-work"],
        ["Inbox", "/inbox", Inbox, "go-inbox"],
        ["Wiki", "/wiki", BookOpen],
        ["Discussions", "/discussions", MessageSquare],
        ["Pilot chat", "/pilot", Sparkles],
        ...(can(me, "reminders.read") ? [["Reminders", "/reminders", BellRing] as Page] : []),
        ["Search", "/search", Search, "go-search"],
        ["Settings", "/settings/profile", Settings2],
        ["Developer docs", "/docs", null],
    ]
    return [
        ...pages.map(([label, path, Icon, shortcut]) => ({
            id: path,
            label,
            group: "Go to",
            icon: Icon && <Icon size={16} />,
            shortcut,
            run: () => push(path),
        })),
        ...projects.map((project) => ({
            id: "project-" + project.id,
            label: project.key + " " + project.name,
            group: "Projects",
            icon: <ProjectTile project={project} />,
            run: () => push("/projects/" + encodeURIComponent(project.key)),
        })),
    ]
}

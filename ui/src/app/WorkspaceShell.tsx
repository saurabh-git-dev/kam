import { useRouter } from "@tanstack/react-router"
import { useEffect, useState, type ReactNode } from "react"
import { useReadSync } from "../shared/lib/readSync"
import { useShortcuts } from "../shared/keyboard/useShortcuts"
import { projectArea } from "../features/projects/projectArea"
import { Sidebar } from "./Sidebar"
import type { SidebarProject } from "./SidebarProjects"
import { TopBar } from "./TopBar"
import { useUnread } from "./useUnread"
import { WorkspaceKeys } from "./WorkspaceKeys"

const wide = "(min-width: 1024px)"

/** The frame around every page of the workspace: the side bar, the top bar and the page. */
export function WorkspaceShell({
    name,
    projects,
    projectKey,
    projectName,
    person,
    logout,
    children,
    heading,
    commands,
    workspace = "default",
}: {
    name: string
    projects: SidebarProject[]
    projectKey?: string
    projectName?: string
    person: string
    logout: () => void
    children: ReactNode
    heading: string
    commands: ReactNode
    workspace?: string
}) {
    const router = useRouter()
    const [nav, setNav] = useState(window.innerWidth >= 1024)
    useEffect(() => {
        const query = window.matchMedia(wide)
        const resize = () => setNav(query.matches)
        query.addEventListener("change", resize)
        return () => query.removeEventListener("change", resize)
    }, [])
    useEffect(
        () =>
            router.subscribe("onResolved", () => {
                if (window.innerWidth < 1024) setNav(false)
            }),
        [router],
    )
    useShortcuts({ "toggle-sidebar": () => setNav((open) => !open) })
    const area = projectArea()
    const { unread, inProject } = useUnread(workspace)
    useReadSync(workspace)
    useEffect(() => {
        const plain = document.title.replace(/^\(\d+\+?\) /, "")
        document.title = unread ? `(${unread > 99 ? "99+" : unread}) ${plain}` : plain
    }, [unread])
    return (
        <div className="flex h-dvh overflow-hidden bg-bg text-sm text-ink">
            <a
                href="#main"
                className="sr-only z-50 rounded-md bg-panel px-3 py-2 font-medium text-primary-text shadow-float focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
                onClick={(event) => {
                    event.preventDefault()
                    document.getElementById("main")?.focus()
                }}
            >
                Skip to content
            </a>
            {nav && (
                <>
                    <button
                        aria-label="Dismiss navigation"
                        onClick={() => setNav(false)}
                        className="fixed inset-0 z-30 bg-(--k-overlay) lg:hidden"
                    />
                    <Sidebar
                        name={name}
                        projects={projects}
                        projectKey={projectKey}
                        area={area}
                        person={person}
                        logout={logout}
                        heading={heading}
                        workspace={workspace}
                        unread={unread}
                        inProject={inProject}
                        hide={() => setNav(false)}
                    />
                </>
            )}
            <main id="main" tabIndex={-1} className="flex min-w-0 flex-1 flex-col outline-none">
                <TopBar
                    nav={nav}
                    toggleNav={() => setNav(!nav)}
                    projectKey={projectKey}
                    projectName={projectName}
                    heading={heading}
                    workspace={workspace}
                    commands={commands}
                />
                {children}
            </main>
            <WorkspaceKeys />
        </div>
    )
}

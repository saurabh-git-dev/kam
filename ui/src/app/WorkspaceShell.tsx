import { Button } from "@kam/ui"
import { useRouter } from "@tanstack/react-router"
import { AppLink } from "../shared/components/AppLink"
import { AppMark } from "../shared/components/AppMark"
import { PoweredBy } from "../shared/components/PoweredBy"
import { Suspense, useEffect, useState, type ReactNode } from "react"
import { useQuery } from "@tanstack/react-query"
import { liveChangesOptions } from "../shared/api/hooks/inbox"
import { projectChangeCountsOptions } from "../shared/api/hooks/projects"
import { ShowNavigation } from "../shared/lib/navigation"
import { useReadSync } from "../shared/lib/readSync"
import { can, useMe } from "../shared/lib/me"
import {
    BellRing,
    BookOpen,
    ChevronRight,
    FolderKanban,
    Inbox,
    ListChecks,
    LogOut,
    PanelLeft,
    Search,
    Settings2,
    Sparkles,
    UserRound,
    X,
} from "@kam/ui/icons"
import { projectArea } from "../features/projects/projectArea"
import { PilotDot, ReleaseDot, ThemeMenu } from "./pages"
import { navLink, ProjectEntry, sectionURL, sections } from "./ProjectEntry"
const links = [
    ["My work", "my-work", ListChecks],
    ["Inbox", "inbox", Inbox],
    ["Search", "search", Search],
    ["Wiki", "wiki", BookOpen],
    ["Pilot", "pilot", Sparkles],
    ["Reminders", "reminders", BellRing],
] as const

/** How many notices in the inbox are unread, in all and by project. One answer gives both, so they always agree. */
function useUnread(workspace: string) {
    const counts = useQuery({ ...projectChangeCountsOptions(workspace), refetchInterval: 60000 })
    // Someone who turned changes on the board off sees no numbers on the projects either.
    const board = useQuery({ ...liveChangesOptions(workspace), staleTime: Infinity })
    let unread = 0
    for (const count of counts.data?.values() ?? []) unread += count
    return {
        unread,
        inProject: (key: string) =>
            board.data?.showOnBoard === false ? 0 : (counts.data?.get(key) ?? 0),
    }
}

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
    projects: { key: string; name: string }[]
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
    const me = useMe().data
    const [nav, setNav] = useState(window.innerWidth >= 1024)
    useEffect(() => {
        const wide = window.matchMedia("(min-width: 1024px)")
        const resize = () => setNav(wide.matches)
        wide.addEventListener("change", resize)
        return () => wide.removeEventListener("change", resize)
    }, [])
    useEffect(
        () =>
            router.subscribe("onResolved", () => {
                if (window.innerWidth < 1024) setNav(false)
            }),
        [router],
    )
    const area = projectArea()
    const { unread, inProject } = useUnread(workspace)
    useReadSync(workspace)
    useEffect(() => {
        const plain = document.title.replace(/^\(\d+\+?\) /, "")
        document.title = unread ? `(${unread > 99 ? "99+" : unread}) ${plain}` : plain
    }, [unread])
    return (
        <div className="flex h-dvh overflow-hidden">
            <a
                href="#main"
                className="sr-only z-50 rounded-md bg-panel px-3 py-2 font-medium text-accent shadow-sm focus:not-sr-only focus:fixed focus:top-2 focus:left-2"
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
                        className="fixed inset-0 z-30 bg-black/40 lg:hidden"
                    />
                    <aside className="fixed inset-y-0 z-40 flex w-56 shrink-0 flex-col gap-1 border-r bg-sidebar p-3 lg:static">
                        <div className="mb-1 flex items-center gap-2 p-1 text-sm font-semibold">
                            <AppMark size={28} className="shrink-0" />
                            <span className="truncate" title={name}>
                                {name}
                            </span>
                            <button
                                aria-label="Close navigation"
                                className="-my-2 ml-auto p-2.5 lg:hidden"
                                onClick={() => setNav(false)}
                            >
                                <X size={16} />
                            </button>
                        </div>
                        <nav aria-label="Workspace">
                            {links
                                .filter(
                                    ([, path]) => path !== "reminders" || can(me, "reminders.read"),
                                )
                                .map(([title, path, Icon]) => (
                                    <AppLink
                                        className={navLink}
                                        aria-current={heading === title ? "page" : undefined}
                                        key={path}
                                        href={"/" + path}
                                    >
                                        <Icon size={16} />
                                        {title}
                                        {path === "pilot" && (
                                            <Suspense fallback={null}>
                                                <PilotDot workspace={workspace} />
                                            </Suspense>
                                        )}
                                        {path === "inbox" && unread > 0 && (
                                            <span className="ml-auto rounded-sm bg-blue-500/10 px-1.5 text-xs font-medium text-accent">
                                                {unread > 99 ? "99+" : unread}
                                                <span className="sr-only"> unread</span>
                                            </span>
                                        )}
                                    </AppLink>
                                ))}
                        </nav>
                        <AppLink
                            href={"/projects"}
                            className="mt-4 flex items-center justify-between px-2 py-1 text-[11px] font-semibold tracking-wider text-muted uppercase hover:text-foreground"
                        >
                            Projects <FolderKanban size={14} />
                        </AppLink>
                        <nav aria-label="Projects" className="min-h-0 flex-1 overflow-y-auto">
                            {projects.map((p, i) => (
                                <ProjectEntry
                                    key={p.key}
                                    project={p}
                                    url={"/projects/" + encodeURIComponent(p.key)}
                                    area={projectKey === p.key ? area : undefined}
                                    color={i % 2 ? "#9974dd" : "#4899ef"}
                                    unread={inProject(p.key)}
                                />
                            ))}
                        </nav>
                        <div className="border-t pt-2">
                            <AppLink
                                className={navLink}
                                aria-current={heading === "Settings" ? "page" : undefined}
                                href={"/settings/notifications"}
                            >
                                <Settings2 size={16} />
                                Settings
                            </AppLink>
                            <Suspense fallback={<span className={navLink}>Theme</span>}>
                                <ThemeMenu />
                            </Suspense>
                            <div className="flex items-center gap-2 px-2 py-1">
                                <AppLink
                                    className="flex min-w-0 items-center gap-2 hover:text-(--link)"
                                    title="Your settings"
                                    href={"/settings/notifications"}
                                >
                                    <UserRound size={15} />
                                    <span className="truncate">{person}</span>
                                </AppLink>
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="ml-auto"
                                    onClick={logout}
                                    title="Sign out"
                                    aria-label="Sign out"
                                >
                                    <LogOut size={15} />
                                </Button>
                            </div>
                            <div className="flex items-center gap-1 px-2 pt-1">
                                <PoweredBy />
                                <Suspense fallback={null}>
                                    <ReleaseDot />
                                </Suspense>
                            </div>
                        </div>
                    </aside>
                </>
            )}
            <main id="main" tabIndex={-1} className="flex min-w-0 flex-1 flex-col outline-none">
                <header className="flex min-h-13 shrink-0 items-center gap-2 border-b border-line px-4.5 max-[721px]:gap-1 max-[721px]:px-2 max-[721px]:text-xs [&_kbd]:text-[11px]">
                    <span className="relative inline-flex shrink-0">
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label="Toggle navigation"
                            onClick={() => setNav(!nav)}
                        >
                            <PanelLeft size={16} />
                        </Button>
                        {!nav && (
                            <Suspense fallback={null}>
                                <PilotDot
                                    workspace={workspace}
                                    className="pointer-events-none absolute top-0.5 right-0.5"
                                />
                            </Suspense>
                        )}
                    </span>
                    {projectKey ? (
                        <>
                            <h1
                                className="max-w-56 min-w-0 truncate font-semibold"
                                title={projectName}
                            >
                                {projectName ?? projectKey}
                                <span className="sr-only">: {heading}</span>
                            </h1>
                            <nav
                                aria-label="Project"
                                className="flex shrink-0 gap-1 max-md:gap-0 md:ml-2"
                            >
                                {sections.map(([value, title, Icon]) => (
                                    <AppLink
                                        key={value}
                                        href={sectionURL(
                                            "/projects/" + encodeURIComponent(projectKey),
                                            value,
                                        )}
                                        aria-current={area === value ? "page" : undefined}
                                        title={title}
                                        className={
                                            "flex items-center gap-1.5 rounded-md px-2.5 py-1.5 text-[13px] font-medium whitespace-nowrap max-xl:p-2 " +
                                            (area === value
                                                ? "bg-soft text-accent"
                                                : "text-muted hover:bg-soft hover:text-foreground")
                                        }
                                    >
                                        <Icon size={15} />
                                        <span className="max-xl:sr-only">{title}</span>
                                    </AppLink>
                                ))}
                            </nav>
                        </>
                    ) : heading === "Wiki" ? (
                        <h1 className="sr-only">{heading}</h1>
                    ) : (
                        <>
                            <span className="hidden max-w-48 truncate text-muted sm:inline">
                                {name}
                            </span>
                            <ChevronRight className="hidden text-muted sm:block" size={14} />
                            <h1 className="truncate font-semibold">{heading}</h1>
                        </>
                    )}
                    <div
                        className="ml-auto flex shrink-0 items-center gap-2 whitespace-nowrap"
                        id="page-actions"
                    >
                        {commands}
                    </div>
                </header>
                <ShowNavigation value={() => setNav(true)}>{children}</ShowNavigation>
            </main>
        </div>
    )
}
